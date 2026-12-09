package services

import (
	"alexandrie/models"
	"alexandrie/types"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	exportAttachmentsDir = "_attachments"
	exportUntitled       = "Untitled"
	// Linux (ext4, btrfs...) limits a path component to 255 bytes. Keep room for
	// the " (n)" de-duplication suffix and the file extension.
	exportMaxNameBytes = 200
)

// Node roles, as defined by the frontend (helpers/node.ts)
const (
	roleOrganization = 0
	roleWorkspace    = 1
	roleCategory     = 2
	roleDocument     = 3
	roleResource     = 4
)

// Names Windows refuses as a file name, with or without an extension.
var windowsReservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// sanitizeFileName turns a node name into a file name that is valid on Linux, macOS and Windows.
func sanitizeFileName(name string) string {
	name = norm.NFC.String(strings.ToValidUTF8(name, ""))

	var b strings.Builder
	for _, r := range name {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|':
			b.WriteRune('-')
		case unicode.IsControl(r) || r == unicode.ReplacementChar:
			// Drop control characters (including NUL, newlines and tabs)
		default:
			b.WriteRune(r)
		}
	}

	// Windows strips trailing dots and spaces; leading/trailing spaces are confusing everywhere.
	cleaned := strings.TrimRight(strings.TrimSpace(b.String()), ". ")
	cleaned = truncateUTF8(cleaned, exportMaxNameBytes)
	cleaned = strings.TrimRight(cleaned, ". ")

	if cleaned == "" || strings.Trim(cleaned, ".") == "" {
		return exportUntitled
	}

	stem := cleaned
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	if windowsReservedNames[strings.ToUpper(strings.TrimSpace(stem))] {
		cleaned = "_" + cleaned
	}
	return cleaned
}

// truncateUTF8 cuts s to at most max bytes without splitting a rune.
func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// splitExt splits "photo.final.png" into "photo.final" and ".png".
func splitExt(name string) (string, string) {
	ext := path.Ext(name)
	if ext == name || len(ext) > 16 || strings.ContainsAny(ext, " ") {
		return name, ""
	}
	return strings.TrimSuffix(name, ext), ext
}

// nameRegistry hands out unique names per directory. Comparison is case-insensitive
// so that the archive extracts cleanly on macOS and Windows file systems.
type nameRegistry map[string]map[string]bool

func (r nameRegistry) taken(dir, name string) bool {
	return r[dir][strings.ToLower(name)]
}

func (r nameRegistry) reserve(dir, name string) {
	if r[dir] == nil {
		r[dir] = make(map[string]bool)
	}
	r[dir][strings.ToLower(name)] = true
}

// allocate returns a free base name in dir. The file "<base><ext>" is reserved,
// and so is the directory "<base>" when withDir is true.
func (r nameRegistry) allocate(dir, base, ext string, withDir bool) string {
	candidate := base
	for i := 2; ; i++ {
		fileFree := ext == "" || !r.taken(dir, candidate+ext)
		dirFree := (!withDir && ext != "") || !r.taken(dir, candidate)
		if fileFree && dirFree {
			break
		}
		candidate = base + " (" + strconv.Itoa(i) + ")"
	}
	if ext != "" {
		r.reserve(dir, candidate+ext)
	}
	if withDir || ext == "" {
		r.reserve(dir, candidate)
	}
	return candidate
}

func joinPath(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

type exportDocument struct {
	Node *models.Node
	Path string
}

type exportAttachment struct {
	Node      *models.Node
	Path      string
	ObjectKey string // object key inside the user's storage folder (transformed path)
}

// exportPlan maps every exported node to its path inside the archive.
type exportPlan struct {
	Folders     []string // directories, emitted so that empty folders are kept
	Documents   []*exportDocument
	Attachments []*exportAttachment

	docPaths        map[types.Snowflake]string
	docNames        map[types.Snowflake]string
	attachmentPaths map[string]string // object key -> archive path
}

// attachmentBaseAndExt determines the base file name and extension for an attachment node,
// restoring names truncated on upload via metadata original_path and falling back to the
// storage object key's extension when the node name omits or mismatches it.
func attachmentBaseAndExt(r *models.Node, key string) (string, string) {
	rawName := r.Name
	if r.Metadata != nil {
		if orig, ok := (*r.Metadata)["original_path"].(string); ok && orig != "" {
			origBase := path.Base(orig)
			if r.Name == "" || strings.HasPrefix(origBase, r.Name) {
				rawName = origBase
			}
		}
	}
	sanitized := sanitizeFileName(rawName)
	base, ext := splitExt(sanitized)
	keyExt := path.Ext(key)
	if keyExt != "" && !strings.EqualFold(ext, keyExt) {
		base = sanitized
		ext = keyExt
		if len(base)+len(ext) > exportMaxNameBytes {
			if maxBase := exportMaxNameBytes - len(ext); maxBase > 0 {
				base = strings.TrimRight(truncateUTF8(base, maxBase), ". ")
				if base == "" {
					base = exportUntitled
				}
			}
		}
	}
	return base, ext
}

// resourceObjectKey returns the storage key of an uploaded file, relative to the user's folder.
func resourceObjectKey(n *models.Node) string {
	if n.Metadata != nil {
		if p, ok := (*n.Metadata)["transformed_path"].(string); ok && p != "" {
			return p
		}
	}
	if n.ContentCompiled != nil {
		return *n.ContentCompiled
	}
	return ""
}

func sortNodes(nodes []*models.Node) {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i].Order, nodes[j].Order
		if (a == nil) != (b == nil) {
			return a != nil
		}
		if a != nil && b != nil && *a != *b {
			return *a < *b
		}
		return nodes[i].Id < nodes[j].Id
	})
}

// buildExportPlan lays the user's nodes out as a folder tree:
// workspaces and categories become directories, documents become "<name><docExt>",
// and a document with sub-documents also gets a directory of the same name.
func buildExportPlan(nodes []*models.Node, includeAttachments bool, docExt string) *exportPlan {
	plan := &exportPlan{
		docPaths:        make(map[types.Snowflake]string),
		docNames:        make(map[types.Snowflake]string),
		attachmentPaths: make(map[string]string),
	}

	byID := make(map[types.Snowflake]*models.Node, len(nodes))
	for _, n := range nodes {
		byID[n.Id] = n
	}

	children := make(map[types.Snowflake][]*models.Node)
	var roots []*models.Node
	var resources []*models.Node
	for _, n := range nodes {
		if n.Role == roleResource {
			resources = append(resources, n)
			continue
		}
		// Nodes whose parent is not part of the export (e.g. shared folders) become roots
		if n.ParentId != nil {
			if parent, ok := byID[*n.ParentId]; ok && parent.Role != roleResource {
				children[*n.ParentId] = append(children[*n.ParentId], n)
				continue
			}
		}
		roots = append(roots, n)
	}

	names := nameRegistry{}
	visited := make(map[types.Snowflake]bool, len(nodes))
	if includeAttachments && len(resources) > 0 {
		names.reserve("", exportAttachmentsDir)
	}

	var walk func(dir string, list []*models.Node)
	walk = func(dir string, list []*models.Node) {
		sortNodes(list)
		for _, n := range list {
			if visited[n.Id] {
				continue
			}
			visited[n.Id] = true
			kids := children[n.Id]
			base := sanitizeFileName(n.Name)

			if n.Role == roleDocument {
				// Imported notes often keep their extension in their name ("notes.md")
				if stem, ext := splitExt(base); stem != "" && (strings.EqualFold(ext, docExt) || strings.EqualFold(ext, ".markdown")) {
					base = stem
				}
				name := names.allocate(dir, base, docExt, len(kids) > 0)
				docPath := joinPath(dir, name+docExt)
				plan.Documents = append(plan.Documents, &exportDocument{Node: n, Path: docPath})
				plan.docPaths[n.Id] = docPath
				plan.docNames[n.Id] = n.Name
				if len(kids) > 0 {
					sub := joinPath(dir, name)
					plan.Folders = append(plan.Folders, sub)
					walk(sub, kids)
				}
				continue
			}

			name := names.allocate(dir, base, "", true)
			sub := joinPath(dir, name)
			plan.Folders = append(plan.Folders, sub)
			walk(sub, kids)
		}
	}
	walk("", roots)

	var unvisited []*models.Node
	for _, n := range nodes {
		if n.Role != roleResource && !visited[n.Id] {
			unvisited = append(unvisited, n)
		}
	}
	if len(unvisited) > 0 {
		walk("", unvisited)
	}

	if includeAttachments && len(resources) > 0 {
		sortNodes(resources)
		plan.Folders = append(plan.Folders, exportAttachmentsDir)
		for _, r := range resources {
			key := resourceObjectKey(r)
			if key == "" {
				continue
			}
			base, ext := attachmentBaseAndExt(r, key)
			name := names.allocate(exportAttachmentsDir, base, ext, false)
			p := joinPath(exportAttachmentsDir, name+ext)
			plan.Attachments = append(plan.Attachments, &exportAttachment{Node: r, Path: p, ObjectKey: key})
			plan.attachmentPaths[key] = p
		}
	}

	return plan
}

// relativeLink returns the URL-encoded link from the file at "from" to the file at "to".
func relativeLink(from, to string) string {
	fromDir := strings.Split(path.Dir(from), "/")
	if path.Dir(from) == "." {
		fromDir = nil
	}
	target := strings.Split(to, "/")

	common := 0
	for common < len(fromDir) && common < len(target)-1 && fromDir[common] == target[common] {
		common++
	}

	parts := make([]string, 0, len(fromDir)-common+len(target)-common)
	for i := common; i < len(fromDir); i++ {
		parts = append(parts, "..")
	}
	for _, seg := range target[common:] {
		parts = append(parts, url.PathEscape(seg))
	}
	return strings.Join(parts, "/")
}

var (
	// Links to uploaded files: <scheme>://<host>/[<bucket>/]<user id>/<object key>[?query]
	storageURLPattern = regexp.MustCompile(`https?://[^\s()<>"'\[\]]+?/(\d+)/([A-Za-z0-9_-]+(?:\.[A-Za-z0-9]+)?)(\?[^\s()<>"']*)?`)
	// Same-origin relative CDN paths: /[<prefix>/]<user id>/<object key>[?query]
	storageRelURLPattern = regexp.MustCompile(`(^|[\s("'])/(?:[^\s()<>"'\[\]/]+/)*(\d+)/([A-Za-z0-9_-]+(?:\.[A-Za-z0-9]+)?)(\?[^\s()<>"']*)?`)
	// Links to other documents of the app: [<scheme>://<host>[/<subpath>]]/dashboard/docs/<id>[#anchor]
	docLinkPattern = regexp.MustCompile(`(?:https?://[^\s()<>"'\[\]]+?)?/dashboard/docs/(\d+)(#[^\s()<>"']*)?`)
	// Escapes brackets and strips line breaks for Markdown link labels.
	internalLinkLabelEscaper = strings.NewReplacer("[", `\[`, "]", `\]`, "\r", "", "\n", "")
)

func parseFenceOpen(line string) (fenceChar byte, fenceLen int, ok bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || (line[i] != '`' && line[i] != '~') {
		return 0, 0, false
	}
	ch := line[i]
	start := i
	for i < len(line) && line[i] == ch {
		i++
	}
	n := i - start
	if n < 3 {
		return 0, 0, false
	}
	if ch == '`' && strings.IndexByte(line[i:], '`') >= 0 {
		return 0, 0, false
	}
	return ch, n, true
}

func isFenceClose(line string, fenceChar byte, fenceLen int) bool {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	start := i
	for i < len(line) && line[i] == fenceChar {
		i++
	}
	if i-start < fenceLen {
		return false
	}
	for i < len(line) {
		if line[i] != ' ' && line[i] != '\t' {
			return false
		}
		i++
	}
	return true
}

func hasOddBackslashesBefore(s string, idx int) bool {
	count := 0
	for i := idx - 1; i >= 0 && s[i] == '\\'; i-- {
		count++
	}
	return count%2 == 1
}

func isBlankLineAt(s string, idx int) bool {
	for idx < len(s) && (s[idx] == ' ' || s[idx] == '\t') {
		idx++
	}
	return idx < len(s) && (s[idx] == '\n' || (s[idx] == '\r' && idx+1 < len(s) && s[idx+1] == '\n'))
}

func findClosingBackticks(s string, from, count int) (int, bool) {
	for i := from; i < len(s); {
		if s[i] == '\n' {
			i++
			if isBlankLineAt(s, i) {
				return 0, false
			}
			continue
		}
		if s[i] == '`' {
			start := i
			for i < len(s) && s[i] == '`' {
				i++
			}
			if i-start == count {
				return start, true
			}
			continue
		}
		i++
	}
	return 0, false
}

func transformOutsideInlineCode(s string, fn func(string) string, b *strings.Builder) {
	plainStart := 0
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		if hasOddBackslashesBefore(s, i) {
			i++
			continue
		}
		runStart := i
		for i < len(s) && s[i] == '`' {
			i++
		}
		runLen := i - runStart
		if closeStart, ok := findClosingBackticks(s, i, runLen); ok {
			if plainStart < runStart {
				b.WriteString(fn(s[plainStart:runStart]))
			}
			b.WriteString(s[runStart : closeStart+runLen])
			i = closeStart + runLen
			plainStart = i
		}
	}
	if plainStart < len(s) {
		b.WriteString(fn(s[plainStart:]))
	}
}

// transformOutsideCode splits Markdown into code regions (fenced code blocks and inline code spans)
// and non-code segments, applying fn only to non-code segments.
func transformOutsideCode(content string, fn func(string) string) string {
	var b strings.Builder
	b.Grow(len(content))

	plainStart := 0
	inFence := false
	var fenceChar byte
	var fenceLen int
	fenceStart := 0

	for pos := 0; pos < len(content); {
		lineStart := pos
		nl := strings.IndexByte(content[pos:], '\n')
		var lineEnd int
		var lineBodyEnd int
		if nl < 0 {
			lineEnd = len(content)
			lineBodyEnd = lineEnd
		} else {
			lineEnd = pos + nl + 1
			lineBodyEnd = pos + nl
		}
		if lineBodyEnd > lineStart && content[lineBodyEnd-1] == '\r' {
			lineBodyEnd--
		}
		line := content[lineStart:lineBodyEnd]

		if !inFence {
			if ch, n, ok := parseFenceOpen(line); ok {
				if plainStart < lineStart {
					transformOutsideInlineCode(content[plainStart:lineStart], fn, &b)
				}
				inFence = true
				fenceChar = ch
				fenceLen = n
				fenceStart = lineStart
			}
		} else if isFenceClose(line, fenceChar, fenceLen) {
			b.WriteString(content[fenceStart:lineEnd])
			inFence = false
			plainStart = lineEnd
		}

		pos = lineEnd
	}

	if inFence {
		b.WriteString(content[fenceStart:])
	} else if plainStart < len(content) {
		transformOutsideInlineCode(content[plainStart:], fn, &b)
	}
	return b.String()
}

func isDisallowedBeforeInternalLink(b byte) bool {
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') ||
		b == '_' || b == '#' || b == '&' || b == '/' || b == '.' || b == '-'
}

func (p *exportPlan) rewriteNativeInternalLinks(text, docPath string) string {
	if strings.IndexByte(text, '#') < 0 {
		return text
	}

	var b strings.Builder
	last := 0
	for i := 0; i < len(text); i++ {
		if text[i] != '#' {
			continue
		}
		if i > 0 && isDisallowedBeforeInternalLink(text[i-1]) {
			continue
		}
		j := i + 1
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		digitCount := j - (i + 1)
		if digitCount < 15 || digitCount > 20 {
			i = j - 1
			continue
		}
		digits := text[i+1 : j]
		id, err := strconv.ParseUint(digits, 10, 64)
		if err != nil {
			i = j - 1
			continue
		}
		target, ok := p.docPaths[types.Snowflake(id)]
		if !ok {
			i = j - 1
			continue
		}
		label := internalLinkLabelEscaper.Replace(p.docNames[types.Snowflake(id)])
		if label == "" {
			label = "#" + digits
		}
		if b.Len() == 0 && last == 0 {
			b.Grow(len(text))
		}
		b.WriteString(text[last:i])
		b.WriteByte('[')
		b.WriteString(label)
		b.WriteString("](")
		b.WriteString(relativeLink(docPath, target))
		b.WriteByte(')')
		last = j
		i = j - 1
	}
	if last == 0 {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

// rewriteLinks points links to uploaded files and to other documents at their copy in the archive.
func (p *exportPlan) rewriteLinks(content, docPath string, userID types.Snowflake) string {
	owner := strconv.FormatUint(uint64(userID), 10)
	return transformOutsideCode(content, func(segment string) string {
		if len(p.attachmentPaths) > 0 {
			rewriteStorageMatch := func(prefix, userIDStr, key, match string) string {
				if userIDStr != owner {
					return match
				}
				if target, ok := p.attachmentPaths[key]; ok {
					return prefix + relativeLink(docPath, target)
				}
				return match
			}
			segment = storageURLPattern.ReplaceAllStringFunc(segment, func(match string) string {
				m := storageURLPattern.FindStringSubmatch(match)
				return rewriteStorageMatch("", m[1], m[2], match)
			})
			segment = storageRelURLPattern.ReplaceAllStringFunc(segment, func(match string) string {
				m := storageRelURLPattern.FindStringSubmatch(match)
				return rewriteStorageMatch(m[1], m[2], m[3], match)
			})
		}

		segment = docLinkPattern.ReplaceAllStringFunc(segment, func(match string) string {
			m := docLinkPattern.FindStringSubmatch(match)
			id, err := strconv.ParseUint(m[1], 10, 64)
			if err != nil {
				return match
			}
			if target, ok := p.docPaths[types.Snowflake(id)]; ok {
				return relativeLink(docPath, target) + m[2]
			}
			return match
		})

		return p.rewriteNativeInternalLinks(segment, docPath)
	})
}

func yamlQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", "", "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// buildFrontMatter returns the YAML front-matter of a document. Keys match the
// single-document export of the app (title, description, tags) so files can be re-imported.
func buildFrontMatter(n *models.Node) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("title: " + yamlQuote(n.Name) + "\n")
	if n.Description != nil && strings.TrimSpace(*n.Description) != "" {
		b.WriteString("description: " + yamlQuote(*n.Description) + "\n")
	}
	if n.Tags != nil && strings.TrimSpace(*n.Tags) != "" {
		b.WriteString("tags: " + strings.TrimSpace(strings.NewReplacer("\r", "", "\n", " ").Replace(*n.Tags)) + "\n")
	}
	if n.CreatedTimestamp > 0 {
		b.WriteString("created: " + time.UnixMilli(n.CreatedTimestamp).UTC().Format(time.RFC3339) + "\n")
	}
	if n.UpdatedTimestamp > 0 {
		b.WriteString("updated: " + time.UnixMilli(n.UpdatedTimestamp).UTC().Format(time.RFC3339) + "\n")
	}
	b.WriteString("---\n\n")
	return b.String()
}
