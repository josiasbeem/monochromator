package vscode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The injection grammars add one of these meta scopes around a token. A
// foreign theme has no rule for them and shows the code unchanged; the scope*
// lists in generate.go give them the style of their rule in the spec.
const (
	metaType         = "meta.type.monochromator"         // rule 3: types
	metaConstructor  = "meta.constructor.monochromator"  // rule 4: functions and constructors
	metaKeyword      = "meta.keyword.monochromator"      // rule 2: keywords
	metaLiteral      = "meta.literal.monochromator"      // rule 5: literals
	metaPlaceholder  = "meta.placeholder.monochromator"  // rule 6: escapes, placeholders, interpolation
	metaPunctuation  = "meta.punctuation.monochromator"  // rule 7: operators, punctuation
	metaSelf         = "meta.self.monochromator"         // rule 7: self and this
	metaName         = "meta.name.monochromator"         // rule 1: names
	metaFlag         = "meta.flag.monochromator"         // rule 1: shell flags
	metaDocTag       = "meta.doctag.monochromator"       // rule 9: doc tags
	metaRawString    = "meta.rawstring.monochromator"    // marker without a style
	metaTypeOperator = "meta.typeoperator.monochromator" // marker without a style
	metaEnumBody     = "meta.enumbody.monochromator"     // marker without a style
	metaGenerics     = "meta.generics.monochromator"     // marker without a style
	metaFnArguments  = "meta.fnarguments.monochromator"  // marker without a style
)

// An injection adds patterns to the grammar that VS Code uses for a language;
// it does not replace that grammar. A selector with "L:" wins against the
// grammar at the same position: then each pattern copies the match and the
// inner scopes of the grammar rule it replaces. Without "L:" a pattern only
// takes text that no rule of the grammar matches.
type injection struct {
	file     string // file name in editors/vscode/syntaxes
	injectTo []string
	selector string
	patterns []rule
	// The rules that a pattern includes with #name.
	repository map[string]rule
}

// A rule is one TextMate pattern with the keys that the injections use.
type rule struct {
	Match               string          `json:"match,omitempty"`
	Begin               string          `json:"begin,omitempty"`
	End                 string          `json:"end,omitempty"`
	Name                string          `json:"name,omitempty"`
	ContentName         string          `json:"contentName,omitempty"`
	ApplyEndPatternLast bool            `json:"applyEndPatternLast,omitempty"`
	Include             string          `json:"include,omitempty"`
	Captures            map[string]rule `json:"captures,omitempty"`
	BeginCaptures       map[string]rule `json:"beginCaptures,omitempty"`
	EndCaptures         map[string]rule `json:"endCaptures,omitempty"`
	Patterns            []rule          `json:"patterns,omitempty"`
}

// The this injections of TypeScript and JavaScript share these. this before a
// dot (also ?. and !.) stays dim, as the object of a member. this and super
// before a parenthesis are the names of calls (new this(), super()) and get the
// style of a function. In all other positions, this looks like a variable. The
// rules are copies of this-literal and super-literal with a lookahead. Types
// stay out: there this is the type of the object and keeps its dim style
// (typescript.json). The expressions of a template string are code, its text is
// not. Text in JSX is not code.
//
// An L: injection wins against an empty match of the grammar at the same
// position. The grammar starts and ends some regions with an empty match, and
// the injection must not move these borders. For this reason the first
// injection does not touch these places:
//   - this before a parenthesis: meta.function-call starts at the name. The
//     second injection marks the name only inside meta.function-call.
//   - this before a colon: the grammar marks an object key there. A this in a
//     ternary (c ? this : x) also stays dim.
//   - this directly after the => of an arrow function without a block: the
//     body starts where meta.arrow ends.
//   - parameters: there the grammar also gives this variable.parameter. The
//     theme shows this with variable.parameter as text.
const (
	scriptThisExclude = " - (comment | (string - meta.template.expression) | meta.type.annotation | meta.return.type | meta.type.parameters | meta.type.declaration | meta.type.function.return | meta.type.paren.cover | meta.type.tuple | meta.parameters | (meta.arrow - (meta.arrow meta.block)) | (meta.jsx.children - meta.embedded.expression) | (meta.embedded.expression meta.jsx.children))"
	scriptThisAlone   = `(?<!=>)(?<!=>\s)(?<![_$[:alnum:]])(?:(?<=\.\.\.)|(?<!\.))this\b(?!\$)(?!\s*(?:[?!]?\.|\(|:))`
	scriptThisCall    = `(?<![_$[:alnum:]])(?:(?<=\.\.\.)|(?<!\.))this\b(?!\$)(?=\s*\()`
	scriptSuperCall   = `(?<![_$[:alnum:]])(?:(?<=\.\.\.)|(?<!\.))super\b(?!\$)(?=\s*\()`
)

// The package name of a qualified type (testing.T, *http.Request) is one match
// of the \w+ rule in a type capture of the Go grammar, and it gets the scope of
// the type. vscode-textmate searches a capture with patterns only up to the
// end of the capture, so \z finds a name that ends the capture. On the line
// itself \z never matches, because the line ends with an added newline: there
// the package name has another scope already. The type captures have no names,
// so the lookbehinds name the places where a type starts. One regex, because
// each pattern of an injection costs one more search at each position.
const (
	goName = `[A-Za-z_]\w*+`
	// More names in the same capture: a, b *pkg.T or x, y pkg.T.
	goMoreNames = `(?:,[ \t]*\**` + goName + `(?:\.` + goName + `)?)*`
	goTypeStart = `(?:` +
		`[(\]]` + // (pkg.T, ]pkg.T
		`|\.\.\.` + // ...pkg.T
		`|\(\*+` + // (*pkg.T
		`|[\w)]\s+\*+` + // x *pkg.T
		`|\[\]\*+` + // []*pkg.T
		`|\bmap\[[^\[\]]*\]\*+` + // map[K]*pkg.T
		`|[\s(\[{,=]&` + // &pkg.T{
		`|[\w)]\s+` + // x pkg.T
		`|\([^()]*,\s*\**` + // (a, pkg.T
		`|(?:[\w)\]]\s|:)=\s` + // = pkg.T, := pkg.T
		`|[\w"\']:\s+` + // Key: pkg.T{
		`)`
	// A case of a select (case v := <-c.x) has the same text as a type.
	goPackageAtCaptureEnd = `(?=\.` + goName + goMoreNames + `(?:[ \t]*=|[,)])?[ \t]*\z)(?<=` + goTypeStart + `\w+)(?<!\bcase\s+\**\w+)`
	// map[pkg.K]V: the capture of the key type also holds the rest of the line.
	goPackageInMapKey = `(?=\.` + goName + `\][^\n]*\z)(?<=\bmap\[\**\w+)`
	goPackageInNew    = `(?=\.` + goName + `\))(?<=\bnew\(\w+)`
	// var x pkg.T and type X pkg.T at the line end: there the capture is the
	// whole line, and such a line always reaches the same rule of the grammar.
	goPackageAtLineEnd = `(?=\.` + goName + `[ \t]*\n(?![\s\S]))(?<=^[ \t]*(?:var[ \t]+\w+(?:[ \t]*,[ \t]*\w+)*|type[ \t]+\w+(?:[ \t]+=)?)[ \t]+[*\[\]0-9]*\w+)`
	// The grammar also reads the words after if, for, range and switch as
	// types. Predeclared names and keywords are no package names.
	goNotPackage = `(?<!\b(?:if|for|range)\s+[*&!]*\w+)(?<!\bswitch\b.*)` +
		`(?<!\b(?:bool|byte|error|complex64|complex128|float32|float64|int|int8|int16|int32|int64|uint|uint8|uint16|uint32|uint64|uintptr|rune|string|any|comparable|true|false|nil|iota|break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var))`
	goPackageQualifier = `\b` + goName + `(?=\.[A-Za-z_])(?:` + goPackageAtCaptureEnd + `|` + goPackageInMapKey + `|` + goPackageInNew + `|` + goPackageAtLineEnd + `)` + goNotPackage
)

// The numeric types of the Rust grammar, as it lists them for a type and for
// the suffix of a number. rustNumberTail is what its decimal rule can take
// after "0.": more digits, an exponent and a suffix. With one of these the
// rule reads a float (0.e1, 0._1, 0.f32), also where the dot is an access.
const (
	rustNumberTypes = `(?:f32|f64|i128|i16|i32|i64|i8|isize|u128|u16|u32|u64|u8|usize)`
	rustNumberTail  = `(?:[\d_]+(?:[Ee][+-]?[\d_]+)?` + rustNumberTypes + `?|[Ee][+-]?[\d_]+` + rustNumberTypes + `?|` + rustNumberTypes + `)\b`
)

// The name of an own enum variant has a lowercase letter: a name in capitals
// after :: is a constant (u8::MAX). Some, None, Ok and Err have rules of
// their own in the grammar. rustVariantUse finds the name after X:: or Self::
// in a value or a pattern. One regex, because each pattern of an injection
// costs one more search at each position.
const (
	rustVariantName = `(?!(?:Some|None|Ok|Err)\b)[A-Z][A-Za-z0-9_]*[a-z][A-Za-z0-9_]*\b`
	rustVariantUse  = `(?<=(?:^|[^A-Za-z0-9_])(?:[A-Z][A-Za-z0-9_]+|Self)::)` + // after X:: or Self::
		`(?=` + rustVariantName + `\s*(?:=|\||\)|,|;|\}|\]|\.|\{|!=|&&|as\b|if\b|$))` + // before a token that can follow a value or a pattern
		`(?<!\bsuper::(?:[A-Za-z_]\w*::)*)` + // not after a super:: path
		// Not in a type position: after ->, <, as, impl, for, dyn and type X =,
		// and a reference after a colon (x: &X::A).
		`(?<!(?:->\s*|<|\b(?:as|impl|for|dyn)\s+|:\s*&\s*|\btype\s+\w+\s*=\s*)(?:&\s*|mut\s+)*(?:[A-Za-z_]\w*::)+)` +
		// Before a single = the name is a variant only in a let pattern (if let
		// X::A = v, also after |); elsewhere it is the type of a declaration
		// (let v: X::A =).
		`(?:(?<=(?:\blet\s+|\|\s*)(?:[A-Za-z_]\w*::)+)|(?![A-Za-z0-9_]+\s*=(?![=>])))` +
		rustVariantName
)

var injections = []injection{
	// Self and self share variable.language.self.rust, the anonymous lifetime
	// '_ shares the scope of 'a. Copies of lvariables and lifetimes. Raw strings
	// share the scope of normal strings but have no interpolation: the marker
	// keeps rust-string.json out of them. Inside generics the Rust grammar has
	// no strings, so the copy does not start one after a name (Encode<"x">).
	//
	// The region of a generic type (Vec<T>) has no scope, and inside it the
	// grammar has no calls and no numbers. Copy of that region with a marker
	// around its content: rust-self.json and rust-path.json stay out of it.
	// Self, Some, None, Ok, Err and names in capitals do not start the copy,
	// because other rules of the grammar take them first.
	{
		file:     "rust.json",
		injectTo: []string{"source.rust"},
		selector: "L:source.rust - (comment | string)",
		patterns: []rule{
			{Begin: `\b(?!(?:Self|Some|None|Ok|Err)\b|[A-Z]{2}[A-Z0-9_]*\b)(_?[A-Z][A-Za-z0-9_]*)(<)`, End: `>`, ContentName: metaGenerics, BeginCaptures: map[string]rule{
				"1": {Name: "entity.name.type.rust"},
				"2": {Name: "punctuation.brackets.angle.rust"},
			}, EndCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.angle.rust"},
			}, Patterns: []rule{
				{Include: "source.rust#block-comments"}, {Include: "source.rust#comments"}, {Include: "source.rust#keywords"}, {Include: "source.rust#lvariables"},
				{Include: "source.rust#lifetimes"}, {Include: "source.rust#punctuation"}, {Include: "source.rust#types"}, {Include: "source.rust#variables"},
			}},
			{Match: `\bSelf\b`, Name: metaType + " variable.language.self.rust"},
			{Match: `(')(_)(?!')\b`, Captures: map[string]rule{
				"1": {Name: "punctuation.definition.lifetime.rust"},
				"2": {Name: metaPunctuation + " entity.name.type.lifetime.rust"},
			}},
			{Begin: `(?<![A-Za-z0-9_])(b?r)(#*)(")`, End: `(")(\2)`, Name: metaRawString + " string.quoted.double.rust", BeginCaptures: map[string]rule{
				"1": {Name: "string.quoted.byte.raw.rust"},
				"2": {Name: "punctuation.definition.string.raw.rust"},
				"3": {Name: "punctuation.definition.string.rust"},
			}, EndCaptures: map[string]rule{
				"1": {Name: "punctuation.definition.string.rust"},
				"2": {Name: "punctuation.definition.string.raw.rust"},
			}},
		},
	},
	// The format spec in {c:?} is in one token with the name. Copy of
	// interpolations, without {{ and without spaces in the spec.
	//
	// The escape rule of the grammar matches \x only up to \x7f and \u{...} only
	// with four to six digits. For all other forms it takes \x or \u alone:
	// the digits stay text of the string, and {e9} becomes an interpolation.
	// Copies of these matches with a marker around the rest of the escape.
	{
		file:     "rust-string.json",
		injectTo: []string{"source.rust"},
		selector: "L:string.quoted.double.rust - " + metaRawString,
		patterns: []rule{
			{Match: `(?<!\{)({)\w*(:[^"{}\s]*)?(})`, Name: "meta.interpolation.rust", Captures: map[string]rule{
				"1": {Name: "punctuation.definition.interpolation.rust"},
				"2": {Name: metaPlaceholder},
				"3": {Name: "punctuation.definition.interpolation.rust"},
			}},
			{Match: `(\\)(x)([89a-fA-F][0-9a-fA-F])`, Captures: map[string]rule{
				"1": {Name: "constant.character.escape.rust constant.character.escape.backslash.rust"},
				"2": {Name: "constant.character.escape.rust"},
				"3": {Name: metaPlaceholder},
			}},
			{Match: `(\\)(u)((\{)(?![0-9a-fA-F]{4,6}\})[0-9a-fA-F_]+(\}))`, Captures: map[string]rule{
				"1": {Name: "constant.character.escape.rust constant.character.escape.backslash.rust"},
				"2": {Name: "constant.character.escape.rust"},
				"3": {Name: "meta.interpolation.rust " + metaPlaceholder},
				"4": {Name: "punctuation.definition.interpolation.rust"},
				"5": {Name: "punctuation.definition.interpolation.rust"},
			}},
		},
	},
	// The same two escapes in a char ('\u{e9}', b'\xff'). A char has no
	// interpolation: there the rest of the escape is text of the char.
	{
		file:     "rust-char.json",
		injectTo: []string{"source.rust"},
		selector: "L:string.quoted.single.char.rust",
		patterns: []rule{
			{Match: `(\\)(x)([89a-fA-F][0-9a-fA-F])`, Captures: map[string]rule{
				"1": {Name: "constant.character.escape.rust constant.character.escape.backslash.rust"},
				"2": {Name: "constant.character.escape.rust"},
				"3": {Name: metaPlaceholder},
			}},
			{Match: `(\\)(u)(\{(?![0-9a-fA-F]{4,6}\})[0-9a-fA-F_]+\})`, Captures: map[string]rule{
				"1": {Name: "constant.character.escape.rust constant.character.escape.backslash.rust"},
				"2": {Name: "constant.character.escape.rust"},
				"3": {Name: metaPlaceholder},
			}},
		},
	},
	// Own enum variants look like constructors; the Rust grammar gives them
	// the scope of a type. A use: see rustVariantUse. A declaration: a name at
	// the start of an entry in the body of enum Name. The copy of that { is a
	// region with a marker, and #braces keeps the inner { } of a struct
	// variant inside it. Generics and the arguments of Fn(...) hold only
	// types: the markers keep this grammar out of them.
	{
		file:     "rust-variants.json",
		injectTo: []string{"source.rust"},
		selector: "L:source.rust - (comment | string | meta.function.definition | meta.attribute | meta.use | " + metaGenerics + " | " + metaFnArguments + ")",
		patterns: []rule{
			{Match: rustVariantUse, Name: metaConstructor + " entity.name.type.rust"},
			{Begin: `(?<=\benum\s+_?[A-Z][A-Za-z0-9_]*\s*(?:<[^{};]*>)?\s*(?:where\b[^{};]*)?)\{`, End: `\}`, ContentName: metaEnumBody, BeginCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.curly.rust"},
			}, EndCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.curly.rust"},
			}, Patterns: []rule{
				{Include: "#braces"},
				{Match: `(?:(?<=[{,\]])|^)\s*(` + rustVariantName + `)(?!\s*\()`, Captures: map[string]rule{
					"1": {Name: metaConstructor + " entity.name.type.rust"},
				}},
				{Include: "source.rust"},
			}},
		},
		repository: map[string]rule{
			"braces": {Begin: `\{`, End: `\}`, BeginCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.curly.rust"},
			}, EndCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.curly.rust"},
			}, Patterns: []rule{
				{Include: "#braces"},
				{Include: "source.rust"},
			}},
		},
	},
	// self is dim only before a dot, as the object of a field; alone and as
	// parameter it looks like a variable. As path (use a::{self}, self::m) it
	// stays dim like super. Copy of lvariables with a lookahead. Attributes
	// (#[instrument(skip(self))]) and extern crate self stay out: there the
	// grammar gives self no scope of its own.
	//
	// Two more copies are in this grammar: they need the same selector, and each
	// injection grammar costs one more search at each token. Fn(A) -> B is a
	// trait, but the call rule takes every name before a parenthesis. Copy of
	// the first meta.function.call rule for the six Fn traits, the only traits
	// with this syntax; after :: the name is an enum variant (ItemKind::Fn).
	// Its arguments are types: the marker keeps rust-variants.json out of them.
	// In x.0.len() the decimal rule takes "0." as a float. Copy of that match
	// for a number before a name: there the dot is always an access. Generics
	// have neither rule in the grammar, so the marker of rust.json keeps the
	// copies out of them.
	{
		file:     "rust-self.json",
		injectTo: []string{"source.rust"},
		selector: "L:source.rust - (comment | string | meta.use | meta.import | meta.attribute | " + metaGenerics + ")",
		patterns: []rule{
			{Match: `\bself\b(?!\s*(?:\.|::))`, Name: metaName + " variable.language.self.rust"},
			{Begin: `\b(Fn|FnMut|FnOnce|AsyncFn|AsyncFnMut|AsyncFnOnce)(\()(?<!::(?:Fn|FnMut|FnOnce|AsyncFn|AsyncFnMut|AsyncFnOnce)\()`, End: `\)`, Name: "meta.function.call.rust", ContentName: metaFnArguments, BeginCaptures: map[string]rule{
				"1": {Name: metaType + " entity.name.function.rust"},
				"2": {Name: "punctuation.brackets.round.rust"},
			}, EndCaptures: map[string]rule{
				"0": {Name: "punctuation.brackets.round.rust"},
			}, Patterns: []rule{
				{Include: "source.rust#block-comments"}, {Include: "source.rust#comments"}, {Include: "source.rust#attributes"}, {Include: "source.rust#keywords"},
				{Include: "source.rust#lvariables"}, {Include: "source.rust#constants"}, {Include: "source.rust#gtypes"}, {Include: "source.rust#functions"},
				{Include: "source.rust#lifetimes"}, {Include: "source.rust#macros"}, {Include: "source.rust#namespaces"}, {Include: "source.rust#punctuation"},
				{Include: "source.rust#strings"}, {Include: "source.rust#types"}, {Include: "source.rust#variables"},
			}},
			{Match: `\b(\d[\d_]*)(\.)(?=[A-Za-z_])(?!` + rustNumberTail + `)`, Name: "constant.numeric.decimal.rust", Captures: map[string]rule{
				"2": {Name: metaPunctuation + " punctuation.separator.dot.decimal.rust"},
			}},
		},
	},
	// A type before :: (Vec::new, Ordering::Less, u8::MAX) has the scope of a
	// type only on the top level. In the arguments of a call, in a signature
	// and in use the namespace rule of the grammar comes first, and the type
	// looks like a module. Copy of namespaces for names with a capital and for
	// the primitive types, only in these three regions. The lookaheads leave
	// the names that other rules of the grammar take first there: Self, Some,
	// constants in capitals, a call with a turbofish. A primitive type after
	// :: is a module (std::str::from_utf8). Generics and the body of an enum
	// use other rule lists, where the type rule comes first; the markers keep
	// the copy out of them.
	{
		file:     "rust-path.json",
		injectTo: []string{"source.rust"},
		selector: "L:(meta.function.call.rust | meta.function.definition.rust | meta.use.rust) - (comment | string | meta.attribute | " + metaGenerics + " | " + metaEnumBody + ")",
		patterns: []rule{
			{Match: `\b((?!(?:Self|Some|None|Ok|Err)\b|[A-Z]{2}[A-Z0-9_]*\b)_?[A-Z][A-Za-z0-9_]*|(?<!::)(?:bool|char|str|` + rustNumberTypes + `))(?!::<.*>\()(::)`, Captures: map[string]rule{
				"1": {Name: metaType + " entity.name.namespace.rust"},
				"2": {Name: "keyword.operator.namespace.rust"},
			}},
		},
	},
	// The C grammar gives the name after struct, union and enum, the library
	// types without _t and the dot of a designator no scope.
	{
		file:     "c.json",
		injectTo: []string{"source.c"},
		selector: "source.c - (comment | string)",
		patterns: []rule{
			{Match: `(?<=\bstruct\s|\bunion\s|\benum\s)[A-Za-z_]\w*`, Name: metaType},
			{Match: `\b(?:FILE|va_list|jmp_buf)\b`, Name: metaType},
			{Match: `\.(?=[A-Za-z_])`, Name: metaPunctuation},
		},
	},
	// A class as qualifier (Objects.requireNonNull) has the scope of a variable.
	// Copy of #objects for capitalized names with a lowercase letter; a
	// mixed-case member (Map.Entry) is a nested type that other rules own.
	{
		file:     "java.json",
		injectTo: []string{"source.java"},
		selector: "L:source.java - (comment | string | meta.import.java)",
		patterns: []rule{
			{Match: `(?<![\w$])(?<!\bnew\s)[A-Z][A-Z0-9_$]*[a-z][\w$]*(?=\s*\.\s*(?:[a-z_$][\w$]*|[A-Z][A-Z0-9_$]*)\b)`, Name: metaType + " variable.other.object.java"},
		},
	},
	// Only the whole import path has a scope.
	{
		file:     "java-import.json",
		injectTo: []string{"source.java"},
		selector: "storage.modifier.import.java - comment",
		patterns: []rule{
			{Match: `\b[A-Z][A-Z0-9_$]*[a-z][\w$]*\b`, Name: metaType},
		},
	},
	// The escape rule \. covers only \u of \u2014.
	{
		file:     "java-string.json",
		injectTo: []string{"source.java"},
		selector: "L:(string.quoted.double.java | string.quoted.single.java | string.quoted.triple.java)",
		patterns: []rule{
			{Match: `(\\u)([0-9a-fA-F]{4})`, Captures: map[string]rule{
				"1": {Name: "constant.character.escape.java"},
				"2": {Name: metaPlaceholder},
			}},
		},
	},
	// this is dim only before a dot or :: (this.x, this::m), as the object of
	// a member; alone it looks like a variable. this(...) and super(...) call
	// a constructor and get the style of a function. Copies of
	// constants-and-special-vars with a lookahead. A qualified this or super
	// (Outer.this.x, I.super.m()) is a property for the grammar: a copy of its
	// property rule makes it dim there too. Method headers stay out, because the
	// grammar gives the receiver parameter (Outer this) variable.parameter.
	{
		file:     "java-this.json",
		injectTo: []string{"source.java"},
		selector: "L:source.java - (comment | string | meta.method.identifier)",
		patterns: []rule{
			{Match: `\bthis\b(?=\s*\()`, Name: metaConstructor + " variable.language.this.java"},
			{Match: `\bsuper\b(?=\s*\()`, Name: metaConstructor + " variable.language.java"},
			{Match: `\bthis\b(?!\s*(?:\.|::|\())`, Name: metaName + " variable.language.this.java"},
			{Match: `(\.)\s*(this|super)(?=\s*\.\s*[a-zA-Z_$][\w$]*)`, Captures: map[string]rule{
				"1": {Name: "punctuation.separator.period.java"},
				"2": {Name: metaSelf + " variable.other.object.property.java"},
			}},
		},
	},
	// this is dim only before a dot (also ?. and !.), as the object of a
	// member; alone it looks like a variable. this(...) and base(...) in a
	// constructor initializer call a constructor and get the style of a
	// function. The grammar starts its constructor-initializer region at the
	// name. For this reason the injection copies that region and marks the
	// name: a plain match would win against the region and leave the
	// arguments to the rule for parameter lists. A this before a name is the
	// modifier of an extension method (this string s) and stays out; is, as,
	// switch and with after this are operators. base before an index
	// (base[0]) is not the object of a member and looks like a variable.
	{
		file:     "csharp-this.json",
		injectTo: []string{"source.cs"},
		selector: "L:source.cs - (comment | (string - meta.embedded.interpolation))",
		patterns: []rule{
			{
				Begin:         `\b(base|this)\b\s*(?=\()`,
				BeginCaptures: map[string]rule{"1": {Name: metaConstructor + " variable.language.$1.cs"}},
				End:           `(?<=\))`,
				Patterns:      []rule{{Include: "source.cs#argument-list"}},
			},
			{Match: `\bthis\b(?!\s*(?:[?!]?\.|\())(?!\s+(?!(?:is|as|switch|with)\b)[@_[:alpha:]])`, Name: metaName + " variable.language.this.cs"},
			{Match: `\bbase\b(?=\s*\[)`, Name: metaName + " variable.language.base.cs"},
		},
	},
	// Braces after commands like \title have no scope.
	{
		file:     "latex.json",
		injectTo: []string{"text.tex.latex", "text.tex"},
		selector: "text.tex - (comment | markup.raw | meta.embedded | source | string)",
		patterns: []rule{
			{Match: `[{}]`, Name: metaPunctuation},
		},
	},
	// = < > in math have no scope. The spaces keep the rule out of files with
	// an unpaired $, where the grammar reads prose and XML as math.
	{
		file:     "latex-math.json",
		injectTo: []string{"text.tex.latex", "text.tex"},
		selector: "meta.math.block - (comment | markup.raw | meta.embedded | source | string)",
		patterns: []rule{
			{Match: `(?<=\s)[=<>](?=\s)`, Name: metaPunctuation},
		},
	},
	// The braces of an initializer have no scope.
	{
		file:     "cpp.json",
		injectTo: []string{"source.cpp"},
		selector: "source.cpp - (comment | string)",
		patterns: []rule{
			{Match: `[{}]`, Name: metaPunctuation},
		},
	},
	// this is dim only before ->, as the object of a member; alone (return
	// *this, run(this), [this]) it looks like a variable. Copy of
	// the_this_keyword with a lookahead. The grammar starts that match at the
	// white space before this, and the copy does the same: only a match at the
	// same position wins. Parameter lists stay out: there the grammar starts
	// each parameter at its first word, and it reads this Self&& self as a
	// type.
	{
		file:     "cpp-this.json",
		injectTo: []string{"source.cpp"},
		selector: "L:source.cpp - (comment | string | meta.function.definition.parameters | meta.parameter)",
		patterns: []rule{
			{Match: `(\s*+)((?<!\w)this(?!\w))(?!\s*->)`, Captures: map[string]rule{
				"2": {Name: metaName + " variable.language.this.cpp"},
			}},
		},
	},
	// $this is dim only before -> or :: ($this->x, $this::C), as the object of
	// a member; alone it looks like a variable. Copy of var_language with a
	// lookahead. Strings stay out: in "$this->x" the grammar reads this as a
	// plain variable. VS Code gives PHP files the root text.html.php, which
	// embeds source.php.
	{
		file:     "php-this.json",
		injectTo: []string{"text.html.php"},
		selector: "L:source.php - (comment | string)",
		patterns: []rule{
			{Match: `(\$)this\b(?!\s*(?:\??->|::|\())`, Name: metaName + " variable.language.this.php", Captures: map[string]rule{
				"1": {Name: "punctuation.definition.variable.php"},
			}},
		},
	},
	// self is dim only before a dot (also &. and ::), as the receiver of a
	// method; alone it looks like a variable. Copy of the self rule with a
	// lookahead. self: is the key of a hash and stays out. Method heads stay
	// out too: the grammar reads def +@ = self as a parameter list.
	{
		file:     "ruby-self.json",
		injectTo: []string{"source.ruby"},
		selector: "L:source.ruby - (comment | (string - meta.embedded) | meta.function.method)",
		patterns: []rule{
			{Match: `\bself\b(?![?!])(?!\s*(?:&?\.|::))(?!:)`, Name: metaName + " variable.language.self.ruby"},
		},
	},
	// self is dim only before a dot or a colon (self.x, self:m()), as the
	// object of a member; alone it looks like a variable. .. joins strings and
	// does not count as a dot. Copy of the self rule with a lookahead.
	// Parameter lists stay out, because there the grammar gives self
	// variable.parameter.
	{
		file:     "lua-self.json",
		injectTo: []string{"source.lua"},
		selector: "L:source.lua - (comment | string | meta.parameter)",
		patterns: []rule{
			{Match: `(?<![^.]\.|:)\b(self)\b(?!\s*(?:\.(?!\.)|:))`, Name: metaName + " variable.language.self.lua"},
		},
	},
	// The Lua grammar gives brackets, commas, dots and colons no scope, so they
	// keep the text color. Without L: the injection only fills these gaps:
	// where the grammar matches at the same place (a parameter list, a long
	// string [[, a label ::x::, a number .5), the grammar wins.
	{
		file:     "lua-punctuation.json",
		injectTo: []string{"source.lua"},
		selector: "source.lua - (comment | string)",
		patterns: []rule{
			{Match: `[()\[\]{},;]|(?<!:):(?!:)|(?<!\.)\.(?![.\d])`, Name: metaPunctuation},
		},
	},
	// Test flags share keyword.operator.logical.shell with && == !. Copy of the
	// flag rule.
	{
		file:     "shell.json",
		injectTo: []string{"source.shell"},
		selector: "L:meta.scope.logical-expression.shell - (string | meta.scope.subshell | meta.parameter-expansion | meta.arithmetic | comment)",
		patterns: []rule{
			{Match: `(?<!\S)-(nt|ot|ef|eq|ne|l[te]|g[te]|[a-hknoprstuwxzOGLSN])\b`, Name: metaFlag + " keyword.operator.logical.shell"},
		},
	},
	// error shares keyword.type.zig with type, void and bool. Copy of the error
	// rule; a quoted name @"error" has no keywords.
	{
		file:     "zig.json",
		injectTo: []string{"source.zig"},
		selector: "L:source.zig - (comment | string | variable.string)",
		patterns: []rule{
			{Match: `\b(error)(?:(\.)(\w+))?\b`, Captures: map[string]rule{
				"1": {Name: metaKeyword + " keyword.type.zig"},
				"2": {Name: "punctuation.accessor.zig"},
				"3": {Name: "entity.name.error.zig"},
			}},
		},
	},
	// null, undefined, true, false and this share support.type.builtin.ts
	// with object, which stays a type through support.type. Copy of
	// type-builtin-literals, only in the type regions that use it. After | and
	// & the grammar opens a region without scope that ends before the next
	// type; an L: rule at that position would win against the end and leave
	// the region open. The first pattern copies that region with a marker,
	// and inside the marker this injection is off. One selector with
	// alternatives: each comma part is an injection of its own with a search
	// of its own.
	{
		file:     "typescript.json",
		injectTo: []string{"source.ts"},
		selector: "L:(meta.type.parameters.ts | meta.type.annotation.ts | meta.type.declaration.ts | meta.return.type.ts | meta.type.function.return.ts | meta.type.paren.cover.ts | meta.type.tuple.ts) - (string | comment | " + metaTypeOperator + ")",
		patterns: []rule{
			{Begin: `[&|](?!\s*\{)`, End: `(?=\S)`, ContentName: metaTypeOperator, BeginCaptures: map[string]rule{
				"0": {Name: "keyword.operator.type.ts"},
			}},
			{Match: `(?<![_$[:alnum:]])(?:(?<=\.\.\.)|(?<!\.))(?:(this)|(null|undefined|true|false))(?![_$[:alnum:]])(?:(?=\.\.\.)|(?!\.))(?!\s*\??:)(?!\s*\()`, Captures: map[string]rule{
				"1": {Name: metaSelf + " support.type.builtin.ts"},
				"2": {Name: metaLiteral + " support.type.builtin.ts"},
			}},
		},
	},
	// The same for TSX.
	{
		file:     "typescriptreact.json",
		injectTo: []string{"source.tsx"},
		selector: "L:(meta.type.parameters.tsx | meta.type.annotation.tsx | meta.type.declaration.tsx | meta.return.type.tsx | meta.type.function.return.tsx | meta.type.paren.cover.tsx | meta.type.tuple.tsx) - (string | comment | " + metaTypeOperator + ")",
		patterns: []rule{
			{Begin: `[&|](?!\s*\{)`, End: `(?=\S)`, ContentName: metaTypeOperator, BeginCaptures: map[string]rule{
				"0": {Name: "keyword.operator.type.tsx"},
			}},
			{Match: `(?<![_$[:alnum:]])(?:(?<=\.\.\.)|(?<!\.))(?:(this)|(null|undefined|true|false))(?![_$[:alnum:]])(?:(?=\.\.\.)|(?!\.))(?!\s*\??:)(?!\s*\()`, Captures: map[string]rule{
				"1": {Name: metaSelf + " support.type.builtin.tsx"},
				"2": {Name: metaLiteral + " support.type.builtin.tsx"},
			}},
		},
	},
	{
		file:     "typescript-this.json",
		injectTo: []string{"source.ts"},
		selector: "L:source.ts" + scriptThisExclude,
		patterns: []rule{{Match: scriptThisAlone, Name: metaName + " variable.language.this.ts"}},
	},
	{
		file:     "typescript-this-call.json",
		injectTo: []string{"source.ts"},
		selector: "L:meta.function-call.ts",
		patterns: []rule{
			{Match: scriptThisCall, Name: metaConstructor + " variable.language.this.ts"},
			{Match: scriptSuperCall, Name: metaConstructor + " variable.language.super.ts"},
		},
	},
	{
		file:     "typescriptreact-this.json",
		injectTo: []string{"source.tsx"},
		selector: "L:source.tsx" + scriptThisExclude,
		patterns: []rule{{Match: scriptThisAlone, Name: metaName + " variable.language.this.tsx"}},
	},
	{
		file:     "typescriptreact-this-call.json",
		injectTo: []string{"source.tsx"},
		selector: "L:meta.function-call.tsx",
		patterns: []rule{
			{Match: scriptThisCall, Name: metaConstructor + " variable.language.this.tsx"},
			{Match: scriptSuperCall, Name: metaConstructor + " variable.language.super.tsx"},
		},
	},
	// VS Code also gives source.js.jsx the injections of source.js (scope
	// prefix). The two JavaScript injections leave JSX to the javascriptreact
	// injections, which keep the scope names of JSX.
	{
		file:     "javascript-this.json",
		injectTo: []string{"source.js"},
		selector: "L:source.js - source.js.jsx" + scriptThisExclude,
		patterns: []rule{{Match: scriptThisAlone, Name: metaName + " variable.language.this.js"}},
	},
	{
		file:     "javascript-this-call.json",
		injectTo: []string{"source.js"},
		selector: "L:meta.function-call.js - meta.function-call.js.jsx",
		patterns: []rule{
			{Match: scriptThisCall, Name: metaConstructor + " variable.language.this.js"},
			{Match: scriptSuperCall, Name: metaConstructor + " variable.language.super.js"},
		},
	},
	{
		file:     "javascriptreact-this.json",
		injectTo: []string{"source.js.jsx"},
		selector: "L:source.js.jsx" + scriptThisExclude,
		patterns: []rule{{Match: scriptThisAlone, Name: metaName + " variable.language.this.js.jsx"}},
	},
	{
		file:     "javascriptreact-this-call.json",
		injectTo: []string{"source.js.jsx"},
		selector: "L:meta.function-call.js.jsx",
		patterns: []rule{
			{Match: scriptThisCall, Name: metaConstructor + " variable.language.this.js.jsx"},
			{Match: scriptSuperCall, Name: metaConstructor + " variable.language.super.js.jsx"},
		},
	},
	// The dot shares constant.other.character-class.regexp with \s \d \w.
	// Copy of regex-character-class without the dot.
	{
		file:     "regexp.json",
		injectTo: []string{"source.ts", "source.tsx", "source.js", "source.js.jsx"},
		selector: "L:(string.regexp.ts | string.regexp.tsx | string.regexp.js) - comment",
		patterns: []rule{
			{Match: `\\[wWsSdDtrnvf]`, Name: metaPlaceholder + " constant.other.character-class.regexp"},
		},
	},
	// The Swift grammar gives dot and comma no scope.
	{
		file:     "swift.json",
		injectTo: []string{"source.swift"},
		selector: "source.swift - (comment | string)",
		patterns: []rule{
			{Match: `[.,]`, Name: metaPunctuation},
		},
	},
	// The same inside \( ), where the content looks like outside the string.
	{
		file:     "swift-interpolation.json",
		injectTo: []string{"source.swift"},
		selector: "meta.embedded.line.swift - (comment | meta.embedded.line.swift string)",
		patterns: []rule{
			{Match: `[.,]`, Name: metaPunctuation},
		},
	},
	// self, super and Self share variable.language.swift. self and super are
	// dim only before a dot (also ?. and !.), as the object of a member; alone
	// self looks like a variable. Self is a type, as in Rust. Copies of the
	// rule in keywords with a lookahead.
	{
		file:     "swift-self.json",
		injectTo: []string{"source.swift"},
		selector: "L:source.swift - (comment | (string - meta.embedded.line))",
		patterns: []rule{
			{Match: `(?<!\.)\b(?:self|super)\b(?=\s*[?!]?\.(?!\.))`, Name: metaSelf + " variable.language.swift"},
			{Match: `(?<!\.)\bSelf\b`, Name: metaType + " variable.language.swift"},
		},
	},
	// The $ of $name and $( ) has no scope of its own. Copies of the two
	// interpolation rules; the first one copies the name pattern of the Julia
	// grammar. Only the strings that interpolate: raw"", r"", '' and var""
	// do not.
	{
		file:     "julia.json",
		injectTo: []string{"source.julia"},
		selector: "L:(string.quoted.double.julia | string.quoted.triple.double.julia | string.docstring.julia | string.interpolated.backtick.julia) - (comment | variable.interpolation.julia)",
		patterns: []rule{
			{Match: `(\$)(?:[[:alpha:]_\p{Lu}\p{Ll}\p{Lt}\p{Lm}\p{Lo}\p{Nl}⅀-⅄∿⊾⊿⊤⊥∂∅-∇∎∏∐∑∞∟∫-∳⋀-⋃◸-◿♯⟘⟙⟀⟁⦰-⦴⨀-⨆⨉-⨖⨛⨜𝛁𝛛𝛻𝜕𝜵𝝏𝝯𝞉𝞩𝟃ⁱ-⁾₁-₎∠-∢⦛-⦯℘℮゛-゜𝟎-𝟡]|[^\P{So}←-⇿]|[^\p{^Sc}$])(?:[[:word:]_!\p{Lu}\p{Ll}\p{Lt}\p{Lm}\p{Lo}\p{Nl}⅀-⅄∿⊾⊿⊤⊥∂∅-∇∎∏∐∑∞∟∫-∳⋀-⋃◸-◿♯⟘⟙⟀⟁⦰-⦴⨀-⨆⨉-⨖⨛⨜𝛁𝛛𝛻𝜕𝜵𝝏𝝯𝞉𝞩𝟃ⁱ-⁾₁-₎∠-∢⦛-⦯℘℮゛-゜𝟎-𝟡]|[^\P{Mn}-¡]|[^\P{Mc}-¡]|[^\P{Nd}-¡]|[^\P{Pc}-¡]|[^\P{Sk}-¡]|[^\P{Me}-¡]|[^\P{No}-¡]|[′-‷⁗]|[^\P{So}←-⇿]|[^\p{^Sc}$])*`, Name: "variable.interpolation.julia", Captures: map[string]rule{
				"1": {Name: metaPlaceholder},
			}},
			{Begin: `(\$)(\()`, End: `\)`, Name: "variable.interpolation.julia", BeginCaptures: map[string]rule{
				"1": {Name: metaPlaceholder},
				"2": {Name: metaPlaceholder + " meta.bracket.julia"},
			}, EndCaptures: map[string]rule{
				"0": {Name: metaPlaceholder + " meta.bracket.julia"},
			}, Patterns: []rule{
				{Include: "source.julia#self_no_for_block"},
			}},
		},
	},
	// The delimiters share meta.embedded.expression.dart with the content.
	// Copies of the two string-interp rules; operators and brackets in ${ }
	// have no scope there. The call rule takes the ( of a call into its match
	// without a scope; a copy of it gives the ( the scope of punctuation. A
	// string in ${ } is again a string with interpolation, so the selector
	// excludes ${ } only outside such a string.
	{
		file:     "dart.json",
		injectTo: []string{"source.dart"},
		selector: "L:string.interpolated - (comment | meta.embedded.expression.dart - (meta.embedded.expression.dart string.interpolated))",
		patterns: []rule{
			{Match: `(\$)([a-zA-Z0-9_]+)`, Name: "meta.embedded.expression.dart", Captures: map[string]rule{
				"1": {Name: metaPlaceholder},
				"2": {Name: "variable.parameter.dart"},
			}},
			{Begin: `\$\{`, End: `\}`, Name: "meta.embedded.expression.dart", BeginCaptures: map[string]rule{
				"0": {Name: metaPlaceholder},
			}, EndCaptures: map[string]rule{
				"0": {Name: metaPlaceholder},
			}, Patterns: []rule{
				{Match: `([_$]*[a-z][a-zA-Z0-9_$]*)(<(?:[a-zA-Z0-9_$<>?]|,\s*|\s+extends\s+)+>)?([!?]?\()`, Captures: map[string]rule{
					"1": {Name: "entity.name.function.dart"},
					"2": {Patterns: []rule{{Include: "source.dart#type-args"}}},
					"3": {Name: metaPunctuation},
				}},
				{Include: "source.dart#expression"},
				{Match: `[-+*/%~!?:<>=&|^.,()\[\]]`, Name: metaPunctuation},
			}},
		},
	},
	// this and super are dim only before a dot (also ?. and the cascade ..),
	// as the object of a member; alone this looks like a variable. this(...)
	// and super(...) call a constructor and get the style of a function.
	// Copies of the rule in constants-and-special-vars with a lookahead.
	{
		file:     "dart-this.json",
		injectTo: []string{"source.dart"},
		selector: "L:source.dart - (comment | (string - meta.embedded.expression))",
		patterns: []rule{
			{Match: `(?<!\$)\b(?:this|super)\b(?!\$)(?=\s*\??\.)`, Name: metaSelf + " variable.language.dart"},
			{Match: `(?<!\$)\b(?:this|super)\b(?!\$)(?=\s*\()`, Name: metaConstructor + " variable.language.dart"},
		},
	},
	// The rule for $name takes $ and the first letter. Copy of that rule. A dot
	// is part of $name only before a name: in "$major.$minor" it is text of
	// the string. Strings in """ """ have a scope of their own.
	{
		file:     "groovy.json",
		injectTo: []string{"source.groovy"},
		selector: "L:(string.quoted.double.groovy | string.quoted.double.multiline.groovy) - (comment | variable.other.interpolated.groovy | source.groovy.embedded)",
		patterns: []rule{
			{Begin: `(\$)\w`, End: `(?=\W)`, Name: "variable.other.interpolated.groovy", ApplyEndPatternLast: true, BeginCaptures: map[string]rule{
				"1": {Name: metaPlaceholder},
			}, Patterns: []rule{
				{Match: `\w`, Name: "variable.other.interpolated.groovy"},
				{Match: `\.(?=[A-Za-z_])`, Name: "keyword.other.dereference.groovy"},
			}},
		},
	},
	// The Groovy grammar gives the content of ${ } no scopes.
	{
		file:     "groovy-interpolation.json",
		injectTo: []string{"source.groovy"},
		selector: "source.groovy.embedded.source - comment",
		patterns: []rule{
			{Match: `\b\d[\d_]*(?:\.\d+)?[a-zA-Z]?\b`, Name: metaLiteral},
			{Match: `[-+*/%=!<>&|?:.,()\[\]]`, Name: metaPunctuation},
		},
	},
	// this and super are dim only before a dot (also ?.), as the object of a
	// member; alone this looks like a variable. this(...) and super(...) call
	// a constructor and get the style of a function. Copies of
	// language-variables with a lookahead. Strings stay out: the grammar gives
	// the content of ${ } no scopes.
	{
		file:     "groovy-this.json",
		injectTo: []string{"source.groovy"},
		selector: "L:source.groovy - (comment | string)",
		patterns: []rule{
			{Match: `\b(?:this|super)\b(?=\s*\??\.(?!\.))`, Name: metaSelf + " variable.language.groovy"},
			{Match: `\b(?:this|super)\b(?=\s*\()`, Name: metaConstructor + " variable.language.groovy"},
		},
	},
	// $this is dim only before a member ($this.x, $this.Foo()), as the object
	// of the member; alone it looks like a variable. The grammar takes $this
	// and its members in one match. Copy of that match for $this with at least
	// one member. Strings stay out, except for $( ).
	{
		file:     "powershell-this.json",
		injectTo: []string{"source.powershell"},
		selector: "L:source.powershell - (comment | (string - meta.embedded))",
		patterns: []rule{
			{Match: `(\$)((?i:This)\b)((?:\.(?:\p{L}|\d|_)+)+\b)`, Captures: map[string]rule{
				"0": {Name: metaSelf + " support.variable.automatic.powershell"},
				"1": {Name: "punctuation.definition.variable.powershell"},
				"3": {Name: "variable.other.member.powershell"},
			}},
		},
	},
	// self is dim only before a dot, as the object of an attribute; alone it
	// looks like a variable, and cls before a dot is dim too. Copies of
	// special-variables with a lookahead. f-strings stay out, because their
	// text and their fields share one scope, and so do parameter lists of
	// functions and lambdas, where a theme rule gives self the color of a
	// parameter. self before a parenthesis or a bracket also stays out:
	// meta.function-call and meta.item-access start there with an empty match,
	// and an L: injection would win against it. Theme rules give the name of
	// the call the style of a function and the name of the item access the
	// style of a variable.
	{
		file:     "python.json",
		injectTo: []string{"source.python"},
		selector: "L:source.python - (comment | string | meta.fstring | meta.function.parameters | meta.function.lambda.parameters)",
		patterns: []rule{
			{Match: `\b(?<!\.)(self)\b(?!\s*[.(\[])`, Captures: map[string]rule{
				"1": {Name: metaName + " variable.language.special.self.python"},
			}},
			{Match: `\b(?<!\.)(cls)\b(?=\s*\.)`, Captures: map[string]rule{
				"1": {Name: metaSelf + " variable.language.special.cls.python"},
			}},
		},
	},
	// The package name of a qualified type looks like a name (rule 1), as std
	// in std::vector. See goPackageQualifier.
	{
		file:     "go-package.json",
		injectTo: []string{"source.go"},
		selector: "L:source.go - (comment | string)",
		patterns: []rule{
			{Match: goPackageQualifier, Name: metaName + " entity.name.type.go"},
		},
	},
	// The grammar gives the whole content of a rune ('a', '\n') one scope; an
	// escape has no scope of its own as in a string. Copy of the escape branch
	// of runes. The marker is the innermost scope, so its own rule wins against
	// the rule of the rune.
	{
		file:     "go-rune.json",
		injectTo: []string{"source.go"},
		selector: "L:string.quoted.rune.go",
		patterns: []rule{
			{Match: `\G\\(?:[0-7]{3}|[abfnrtv\\'"]|x[0-9a-fA-F]{2}|u[0-9a-fA-F]{4}|U[0-9a-fA-F]{8})(?=')`, Name: "constant.other.rune.go " + metaPlaceholder},
		},
	},
	// Code tags in comments (TODO, BUG(name)) have no scope in Go; Python shows
	// them as doc tags. A selector like context.TODO is a name: the first
	// pattern takes it without a scope.
	{
		file:     "go-codetag.json",
		injectTo: []string{"source.go"},
		// Without the parentheses vscode-textmate reads only the first part.
		selector: "(comment.line.double-slash.go | comment.block.go)",
		patterns: []rule{
			{Match: `\.(?:TODO|FIXME|XXX|BUG|NOTE|HACK)\b`},
			{Match: `\b(?:TODO|FIXME|XXX|BUG|NOTE|HACK)\b`, Name: metaDocTag},
		},
	},
}

func (in injection) scopeName() string {
	return "monochromator.injection." + strings.TrimSuffix(in.file, ".json")
}

type grammarFile struct {
	ScopeName         string          `json:"scopeName"`
	InjectionSelector string          `json:"injectionSelector"`
	Patterns          []rule          `json:"patterns"`
	Repository        map[string]rule `json:"repository,omitempty"`
}

func writeGrammar(filePath string, in injection) error {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	// The patterns contain < > and &, which the default escaping would write
	// as \u003c and so on.
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "\t")
	err := encoder.Encode(grammarFile{ScopeName: in.scopeName(), InjectionSelector: in.selector, Patterns: in.patterns, Repository: in.repository})
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, buf.Bytes(), 0o644)
}

// GenerateInjections writes one TextMate injection grammar per entry of
// injections into outputDir. editors/vscode/package.json lists each file
// under contributes.grammars.
func GenerateInjections(outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating directory %s: %w", outputDir, err)
	}
	for _, in := range injections {
		if err := writeGrammar(filepath.Join(outputDir, in.file), in); err != nil {
			return fmt.Errorf("writing %s: %w", in.file, err)
		}
	}
	return nil
}
