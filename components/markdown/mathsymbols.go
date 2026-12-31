// This file is the math symbol tables: the TeX command names and the alphabet maps the
// converter reads. They are data, so they are one place rather than conditions in the code.
package markdown

// latexSymbols names the Greek letters and common symbols a span can
// reference. It is a seed table, not a full TeX enumeration, so an
// absent name falls through to the bare-name rule.
var latexSymbols = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ",
	"varepsilon": "ε", "zeta": "ζ", "eta": "η", "theta": "θ",
	"vartheta": "ϑ", "iota": "ι", "kappa": "κ", "lambda": "λ", "mu": "μ",
	"nu": "ν", "xi": "ξ", "omicron": "ο", "pi": "π", "varpi": "ϖ",
	"rho": "ρ", "varrho": "ϱ", "sigma": "σ", "varsigma": "ς",
	"tau": "τ", "upsilon": "υ", "phi": "ϕ", "varphi": "φ", "chi": "χ",
	"psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ",
	"Pi": "Π", "Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Chi": "Χ",
	"Psi": "Ψ", "Omega": "Ω",
	"infty": "\u221e", "partial": "\u2202", "forall": "\u2200",
	"exists": "\u2203", "emptyset": "\u2205", "nabla": "\u2207",
	"in": "\u2208", "notin": "\u2209", "ni": "\u220b", "prod": "\u220f",
	"sum": "\u2211", "coprod": "\u2210", "int": "\u222b", "iint": "\u222c",
	"le": "\u2264", "leq": "\u2264", "ge": "\u2265", "geq": "\u2265",
	"ne": "\u2260", "neq": "\u2260", "approx": "\u2248", "equiv": "\u2261",
	"sim": "\u223c", "simeq": "\u2243", "cong": "\u2245", "propto": "\u221d",
	"ll": "\u226a", "gg": "\u226b", "subset": "\u2282", "subseteq": "\u2286",
	"supset": "\u2283", "supseteq": "\u2287", "cup": "\u222a", "cap": "\u2229",
	"land": "\u2227", "lor": "\u2228", "neg": "\u00ac", "vee": "\u2228",
	"wedge": "\u2227", "oplus": "\u2295", "ominus": "\u2296",
	"otimes": "\u2297", "oslash": "\u2298", "pm": "\u00b1", "mp": "\u2213",
	"times": "\u00d7", "div": "\u00f7", "cdot": "\u22c5", "ast": "\u2217",
	"star": "\u22c6", "circ": "\u2218", "bullet": "\u2022",
	"to": "\u2192", "rightarrow": "\u2192", "leftarrow": "\u2190",
	"leftrightarrow": "\u2194", "Rightarrow": "\u21d2", "Leftarrow": "\u21d0",
	"Leftrightarrow": "\u21d4", "mapsto": "\u21a6", "uparrow": "\u2191",
	"downarrow": "\u2193",
	"ldots":     "\u2026", "dots": "\u2026", "cdots": "\u22ef", "vdots": "\u22ee",
	"prime": "\u2032", "angle": "\u2220", "perp": "\u22a5", "parallel": "\u2225",
	"hbar": "\u210f", "ell": "\u2113", "Re": "\u211c", "Im": "\u2111",
	"aleph": "\u2135", "top": "\u22a4", "bot": "\u22a5",
	"sqrt": "\u221a", "surd": "\u221a",
	"clubsuit": "\u2663", "diamondsuit": "\u2666", "heartsuit": "\u2665",
	"spadesuit": "\u2660",
	// Big operators a formula spells out.
	"oint": "\u222e", "iiint": "\u222d", "bigcup": "\u22c3", "bigcap": "\u22c2",
	"bigvee": "\u22c1", "bigwedge": "\u22c0", "bigoplus": "\u2a01", "bigotimes": "\u2a02",
	"bigodot": "\u2a00", "biguplus": "\u2a04",
	// Named operators: each renders as its own name.
	"sin": "sin", "cos": "cos", "tan": "tan", "cot": "cot", "sec": "sec", "csc": "csc",
	"arcsin": "arcsin", "arccos": "arccos", "arctan": "arctan", "sinh": "sinh", "cosh": "cosh",
	"tanh": "tanh", "coth": "coth", "log": "log", "ln": "ln", "lg": "lg", "exp": "exp",
	"max": "max", "min": "min", "sup": "sup", "inf": "inf", "det": "det", "dim": "dim",
	"ker": "ker", "deg": "deg", "arg": "arg", "gcd": "gcd", "hom": "hom", "Pr": "Pr",
	"lim": "lim", "limsup": "lim sup", "liminf": "lim inf",
	// Delimiters, which a sizing command such as \left renders through this table.
	"langle": "\u27e8", "rangle": "\u27e9", "lceil": "\u2308", "rceil": "\u2309",
	"lfloor": "\u230a", "rfloor": "\u230b", "lbrace": "{", "rbrace": "}", "lbrack": "[",
	"rbrack": "]", "vert": "|", "Vert": "\u2016", "backslash": "\\", "setbslash": "\u2216",
	// Relations, arrows, and the remaining letters.
	"odot": "\u2299", "setminus": "\u2216", "smallsetminus": "\u2216", "uplus": "\u228e",
	"sqcap": "\u2293", "sqcup": "\u2294", "triangleleft": "\u25c1", "triangleright": "\u25b7",
	"wr": "\u2240", "diamond": "\u22c4", "dagger": "\u2020", "ddagger": "\u2021",
	"amalg": "\u2a3f", "leqslant": "\u2264", "geqslant": "\u2265", "doteq": "\u2250",
	"prec": "\u227a", "succ": "\u227b", "preceq": "\u2aaf", "succeq": "\u2ab0", "asymp": "\u224d",
	"owns": "\u220b", "subsetneq": "\u228a", "supsetneq": "\u228b", "sqsubseteq": "\u2291",
	"sqsupseteq": "\u2292", "vdash": "\u22a2", "dashv": "\u22a3", "models": "\u22a8",
	"vDash": "\u22a8", "nparallel": "\u2226", "mid": "\u2223", "nmid": "\u2224",
	"smile": "\u2323", "frown": "\u2322", "bowtie": "\u22c8", "gets": "\u2190",
	"implies": "\u27f9", "impliedby": "\u27f8", "iff": "\u27fa", "longrightarrow": "\u27f6",
	"longleftarrow": "\u27f5", "longmapsto": "\u27fc", "updownarrow": "\u2195",
	"Uparrow": "\u21d1", "Downarrow": "\u21d3", "nearrow": "\u2197", "searrow": "\u2198",
	"swarrow": "\u2199", "nwarrow": "\u2196", "hookrightarrow": "\u21aa",
	"hookleftarrow": "\u21a9", "rightharpoonup": "\u21c0", "leftharpoonup": "\u21bc",
	"rightleftharpoons": "\u21cc", "nexists": "\u2204", "lnot": "\u00ac", "varnothing": "\u2205",
	"beth": "\u2136", "wp": "\u2118", "imath": "\u0131", "jmath": "\u0237",
	"measuredangle": "\u2221", "triangle": "\u25b3", "square": "\u25a1", "Box": "\u25a1",
	"blacksquare": "\u25a0", "flat": "\u266d", "natural": "\u266e", "sharp": "\u266f",
	"checkmark": "\u2713", "degree": "\u00b0", "dprime": "\u2033", "therefore": "\u2234",
	"because": "\u2235", "dotsc": "\u2026", "dotso": "\u2026", "dotsb": "\u2026",
	"dotsm": "\u2026", "ddots": "\u22f1", "AA": "\u00c5",
}

// latexFonts names the alphabet commands. A command outside a mapped
// range falls back to the plain letter rather than dropping it.
var latexFonts = map[string]string{
	"mathbb": "bb", "mathcal": "cal", "mathbf": "bold", "mathit": "it",
	"mathrm": "rm", "mathsf": "sf", "mathtt": "tt",
}

// latexAccents maps an accent command to its combining mark.
var latexAccents = map[string]string{
	"hat": "\u0302", "widehat": "\u0302", "bar": "\u0304",
	"overline": "\u0305", "tilde": "\u0303", "widetilde": "\u0303",
	"dot": "\u0307", "ddot": "\u0308", "vec": "\u20d7", "check": "\u030c",
	"breve": "\u0306", "acute": "\u0301", "grave": "\u0300",
}

// latexSuperscript maps a rune to its superscript form. A rune with
// no form falls back to a parenthesised plain reading.
var latexSuperscript = map[rune]rune{
	'0': '\u2070', '1': '\u00b9', '2': '\u00b2', '3': '\u00b3',
	'4': '\u2074', '5': '\u2075', '6': '\u2076', '7': '\u2077',
	'8': '\u2078', '9': '\u2079',
	'+': '\u207a', '-': '\u207b', '\u2212': '\u207b', '=': '\u207c', '(': '\u207d', ')': '\u207e',
	'n': '\u207f', 'i': '\u2071', 'T': '\u1d40', '*': '*', '\'': '\u2032', ' ': ' ',
	'a': '\u1d43', 'b': '\u1d47', 'c': '\u1d9c', 'd': '\u1d48',
	'e': '\u1d49', 'f': '\u1da0', 'g': '\u1d4d', 'h': '\u02b0',
	'j': '\u02b2', 'k': '\u1d4f', 'l': '\u02e1', 'm': '\u1d50',
	'o': '\u1d52', 'p': '\u1d56', 'r': '\u02b3', 's': '\u02e2',
	't': '\u1d57', 'u': '\u1d58', 'v': '\u1d5b', 'w': '\u02b7',
	'x': '\u02e3', 'y': '\u02b8', 'z': '\u1dbb',
}

// latexSubscript maps a rune to its subscript form.
var latexSubscript = map[rune]rune{
	'0': '\u2080', '1': '\u2081', '2': '\u2082', '3': '\u2083',
	'4': '\u2084', '5': '\u2085', '6': '\u2086', '7': '\u2087',
	'8': '\u2088', '9': '\u2089',
	'+': '\u208a', '-': '\u208b', '\u2212': '\u208b', '=': '\u208c', '(': '\u208d', ')': '\u208e',
	'a': '\u2090', 'e': '\u2091', 'o': '\u2092', 'x': '\u2093',
	'h': '\u2095', 'k': '\u2096', 'l': '\u2097', 'm': '\u2098',
	'n': '\u2099', 'p': '\u209a', 's': '\u209b', 't': '\u209c',
	// The letters below are the ones Unicode provides a subscript for, which is a different set from
	// the superscript letters: there is no subscript q, and the forms for i, j, r, u, and v live in
	// other blocks. A table that stopped at the Latin block left x_{ij} with no form at all.
	'i': '\u1d62', 'j': '\u2c7c', 'r': '\u1d63', 'u': '\u1d64', 'v': '\u1d65',
}

// latexSpacingPunct maps the punctuation a spacing command is named by to its width in spaces.
// TeX writes these as a backslash and one character rather than a word, so they never reach the
// name table and the converter reads them here.
var latexSpacingPunct = map[byte]int{
	',': 1, ':': 1, ';': 1, '>': 1, ' ': 1,
}

// latexSpacingPunctNegative names the spacing commands that remove space instead of adding it.
// It is a set rather than a table because a negative command contributes nothing at all.
var latexSpacingPunctNegative = map[byte]bool{
	'!': true,
}

// latexSpaceCommands maps a named spacing command to its width in spaces. quad
// is an em, qquad two, and the negative commands contribute nothing so that a
// tight expression stays tight.
var latexSpaceCommands = map[string]int{
	"space": 1, "thinspace": 1, "medspace": 1, "thickspace": 1, "enspace": 1,
	"quad": 2, "qquad": 4,
	"negthinspace": 0, "negmedspace": 0, "negthickspace": 0,
}

// latexVulgar maps a small denominator to its precomposed vulgar
// fraction, which reads better than a stacked slash.
var latexVulgar = map[string]string{
	"1/2": "\u00bd", "1/3": "\u2153", "2/3": "\u2154", "1/4": "\u00bc",
	"3/4": "\u00be", "1/5": "\u2155", "2/5": "\u2156", "3/5": "\u2157",
	"4/5": "\u2158", "1/6": "\u2159", "5/6": "\u215a", "1/8": "\u215b",
	"3/8": "\u215c", "5/8": "\u215d", "7/8": "\u215e",
}
