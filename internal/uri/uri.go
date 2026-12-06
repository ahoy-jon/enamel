package uri

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"cuelang.org/go/cue"
)

const Scheme = "cue://"

// HopKind classifies a single path segment in a cue:// URI.
type HopKind int

const (
	HopIdent HopKind = iota
	HopIndex
	HopQuoted
)

// Hop is a single addressable segment after the package import path.
type Hop struct {
	Kind  HopKind
	Name  string
	Index int
}

// String renders the hop in canonical CUE path notation.
func (h Hop) String() string {
	switch h.Kind {
	case HopIndex:
		return strconv.Itoa(h.Index)
	case HopQuoted:
		return strconv.Quote(h.Name)
	default:
		if needsQuoting(h.Name) {
			return strconv.Quote(h.Name)
		}
		return h.Name
	}
}

// URI is a canonical address of the form cue://<importPath>/<hop1>.<hop2>...
type URI struct {
	ImportPath string
	Hops       []Hop
}

// Parse parses a cue:// URI into its package import path and path hops.
// The last unquoted '/' separates the import path from the dot-separated hops.
// A trailing '/' addresses the package root (zero hops).
func Parse(raw string) (URI, error) {
	if !strings.HasPrefix(raw, Scheme) {
		return URI{}, fmt.Errorf("uri %q: missing %q scheme", raw, Scheme)
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return URI{}, fmt.Errorf("uri %q: contains whitespace", raw)
	}
	rest := strings.TrimPrefix(raw, Scheme)
	if rest == "" {
		return URI{}, fmt.Errorf("uri %q: empty body", raw)
	}

	splitIdx := lastUnquotedSlash(rest)
	if splitIdx <= 0 {
		return URI{}, fmt.Errorf("uri %q: expected cue://<importPath>/<path>", raw)
	}

	rawImport := rest[:splitIdx]
	fieldPath := rest[splitIdx+1:]

	cleanImport := CleanImportPath(rawImport)
	if cleanImport == "" || strings.Contains(cleanImport, "@") {
		return URI{}, fmt.Errorf("uri %q: invalid import path %q", raw, rawImport)
	}

	var hops []Hop
	if fieldPath != "" {
		var err error
		hops, err = ParseHops(fieldPath)
		if err != nil {
			return URI{}, fmt.Errorf("uri %q: %w", raw, err)
		}
	}

	return URI{
		ImportPath: cleanImport,
		Hops:       hops,
	}, nil
}

// ParseHops splits a dot-separated CUE path into typed hops.
// Quoted segments may contain dots and slashes.
func ParseHops(fieldPath string) ([]Hop, error) {
	if fieldPath == "" {
		return nil, nil
	}

	var rawSegments []string
	var cur strings.Builder
	inQuote := false
	escaped := false

	for i := 0; i < len(fieldPath); i++ {
		ch := fieldPath[i]
		if inQuote {
			cur.WriteByte(ch)
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inQuote = false
			}
			continue
		}
		switch ch {
		case '"':
			inQuote = true
			cur.WriteByte(ch)
		case '.':
			rawSegments = append(rawSegments, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(ch)
		}
	}
	if inQuote {
		return nil, errors.New("unterminated quoted segment")
	}
	rawSegments = append(rawSegments, cur.String())

	hops := make([]Hop, 0, len(rawSegments))
	for _, seg := range rawSegments {
		if seg == "" {
			return nil, fmt.Errorf("empty path segment in %q", fieldPath)
		}
		hop, err := parseHop(seg)
		if err != nil {
			return nil, err
		}
		hops = append(hops, hop)
	}
	return hops, nil
}

func parseHop(seg string) (Hop, error) {
	if strings.HasPrefix(seg, `"`) {
		if !strings.HasSuffix(seg, `"`) || len(seg) < 2 {
			return Hop{}, fmt.Errorf("malformed quoted segment %q", seg)
		}
		unquoted, err := strconv.Unquote(seg)
		if err != nil {
			return Hop{}, fmt.Errorf("invalid quoted segment %q: %w", seg, err)
		}
		if !needsQuoting(unquoted) {
			return Hop{Kind: HopIdent, Name: unquoted}, nil
		}
		return Hop{Kind: HopQuoted, Name: unquoted}, nil
	}

	if seg == "_" || seg == "__" {
		return Hop{}, fmt.Errorf("glob token %q is not a canonical URI hop", seg)
	}

	if isAllDigits(seg) {
		n, err := strconv.Atoi(seg)
		if err != nil {
			return Hop{}, fmt.Errorf("invalid list index %q: %w", seg, err)
		}
		return Hop{Kind: HopIndex, Name: seg, Index: n}, nil
	}

	if !isValidIdent(seg) {
		return Hop{}, fmt.Errorf("invalid identifier segment %q", seg)
	}
	return Hop{Kind: HopIdent, Name: seg}, nil
}

// String renders the URI in canonical form.
func (u URI) String() string {
	var b strings.Builder
	b.WriteString(Scheme)
	b.WriteString(CleanImportPath(u.ImportPath))
	b.WriteByte('/')
	for i, h := range u.Hops {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(h.String())
	}
	return b.String()
}

// FieldPath returns the dot-separated canonical field path.
func (u URI) FieldPath() string {
	if len(u.Hops) == 0 {
		return ""
	}
	parts := make([]string, len(u.Hops))
	for i, h := range u.Hops {
		parts[i] = h.String()
	}
	return strings.Join(parts, ".")
}

// IsCanonical reports whether raw is already in canonical cue:// URI form.
func IsCanonical(raw string) bool {
	u, err := Parse(raw)
	if err != nil {
		return false
	}
	return u.String() == raw
}

// ToCuePath converts the URI's hops into a cue.Path suitable for Value.LookupPath.
// rawImportPath must be the raw build.Instance.ImportPath (including any @vN suffix)
// so hidden selectors bind to the right package.
func (u URI) ToCuePath(rawImportPath string) cue.Path {
	return HopsToCuePath(u.Hops, rawImportPath)
}

// HopsToCuePath converts parsed hops into a cue.Path.
func HopsToCuePath(hops []Hop, rawImportPath string) cue.Path {
	if len(hops) == 0 {
		return cue.Path{}
	}
	pkg := rawImportPath
	if pkg == "" {
		pkg = "_"
	}
	sels := make([]cue.Selector, 0, len(hops))
	for _, h := range hops {
		switch h.Kind {
		case HopIndex:
			sels = append(sels, cue.Index(h.Index))
		case HopQuoted:
			sels = append(sels, cue.Str(h.Name))
		default:
			switch {
			case strings.HasPrefix(h.Name, "_#") || strings.HasPrefix(h.Name, "_"):
				sels = append(sels, cue.Hid(h.Name, pkg))
			case strings.HasPrefix(h.Name, "#"):
				sels = append(sels, cue.Def(h.Name))
			default:
				sels = append(sels, cue.Str(h.Name))
			}
		}
	}
	return cue.MakePath(sels...)
}

// FromCuePath builds a canonical URI from a package import path and a cue.Path.
func FromCuePath(importPath string, p cue.Path) URI {
	sels := p.Selectors()
	hops := make([]Hop, 0, len(sels))
	for _, sel := range sels {
		switch sel.Type() {
		case cue.IndexLabel:
			idx := sel.Index()
			hops = append(hops, Hop{Kind: HopIndex, Name: strconv.Itoa(idx), Index: idx})
		case cue.DefinitionLabel, cue.HiddenLabel, cue.HiddenDefinitionLabel:
			hops = append(hops, Hop{Kind: HopIdent, Name: sel.String()})
		default:
			name := sel.Unquoted()
			if needsQuoting(name) {
				hops = append(hops, Hop{Kind: HopQuoted, Name: name})
			} else {
				hops = append(hops, Hop{Kind: HopIdent, Name: name})
			}
		}
	}
	return URI{
		ImportPath: CleanImportPath(importPath),
		Hops:       hops,
	}
}

// CleanImportPath strips @vN version and :pkgname suffixes from a CUE import path.
func CleanImportPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if strings.HasPrefix(p, ":") {
		return strings.TrimPrefix(p, ":")
	}
	if idx := strings.IndexByte(p, ':'); idx >= 0 {
		p = p[:idx]
	}
	if idx := strings.IndexByte(p, '@'); idx >= 0 {
		p = p[:idx]
	}
	return strings.TrimSuffix(p, "/")
}

func lastUnquotedSlash(s string) int {
	inQuote := false
	escaped := false
	last := -1
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inQuote {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inQuote = false
			}
			continue
		}
		switch ch {
		case '"':
			inQuote = true
		case '/':
			last = i
		}
	}
	return last
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isValidIdent(s string) bool {
	if s == "" {
		return false
	}
	body := s
	if strings.HasPrefix(body, "_#") {
		body = body[2:]
	} else if strings.HasPrefix(body, "#") {
		body = body[1:]
	}
	if body == "" {
		return false
	}
	for i, r := range body {
		if i == 0 {
			if !(unicode.IsLetter(r) || r == '_' || r == '$') {
				return false
			}
		} else {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$') {
				return false
			}
		}
	}
	return true
}

func needsQuoting(s string) bool {
	if s == "" || s == "_" || s == "__" || isAllDigits(s) {
		return true
	}
	return !isValidIdent(s)
}
