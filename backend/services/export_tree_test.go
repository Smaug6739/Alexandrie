package services

import (
	"alexandrie/models"
	"alexandrie/types"
	"archive/zip"
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func strPtr(s string) *string { return &s }

func idPtr(id types.Snowflake) *types.Snowflake { return &id }

func TestSanitizeFileName(t *testing.T) {
	cases := map[string]string{
		"Notes":                   "Notes",
		"a/b\\c:d*e?f\"g<h>i|j":   "a-b-c-d-e-f-g-h-i-j",
		"  trailing dots...  ":    "trailing dots",
		"line\nbreak\ttab\x00nul": "linebreaktabnul",
		"":                        exportUntitled,
		"...":                     exportUntitled,
		"..":                      exportUntitled,
		"CON":                     "_CON",
		"con.txt":                 "_con.txt",
		"Lpt9":                    "_Lpt9",
		"Console":                 "Console",
		"Café":                    "Café",
		"Café":                   "Café", // NFD (macOS) is normalized to NFC
		"Side question (-btw)":    "Side question (-btw)",
	}
	for in, want := range cases {
		if got := sanitizeFileName(in); got != want {
			t.Errorf("sanitizeFileName(%q) = %q, want %q", in, got, want)
		}
	}

	long := strings.Repeat("é", 300)
	got := sanitizeFileName(long)
	if len(got) > exportMaxNameBytes || !strings.HasPrefix(long, got) {
		t.Errorf("long name not truncated on a rune boundary: %d bytes", len(got))
	}
}

func TestBuildExportPlanTree(t *testing.T) {
	order1, order2 := 1, 2
	nodes := []*models.Node{
		{Id: 1, Name: "Learn", Role: roleWorkspace, Order: &order2},
		{Id: 2, Name: "Google", Role: roleWorkspace, ParentId: idPtr(1)},
		{Id: 3, Name: "Gemini", Role: roleDocument, ParentId: idPtr(2)},
		{Id: 4, Name: "Shop", Role: roleWorkspace, Order: &order1},
		{Id: 5, Name: "Watch: Band?", Role: roleDocument, ParentId: idPtr(4)},
		{Id: 6, Name: "watch- band-", Role: roleDocument, ParentId: idPtr(4)},
		{Id: 7, Name: "Parent", Role: roleDocument, ParentId: idPtr(4)},
		{Id: 8, Name: "Child", Role: roleDocument, ParentId: idPtr(7)},
		{Id: 9, Name: "Empty", Role: roleCategory},
		{Id: 10, Name: "Root note", Role: roleDocument},
		{Id: 11, Name: "Orphan", Role: roleDocument, ParentId: idPtr(999)},
		{Id: 12, Name: "learn", Role: roleCategory}, // case-insensitive clash with "Learn"
		{Id: 14, Name: "imported.md", Role: roleDocument},
		{Id: 15, Name: "README.MARKDOWN", Role: roleDocument},
		{Id: 13, Name: "shot.png", Role: roleResource, Metadata: &types.JSONB{"transformed_path": "13.png"}},
	}

	plan := buildExportPlan(nodes, true, ".md")

	wantDocs := map[types.Snowflake]string{
		3:  "Learn/Google/Gemini.md",
		5:  "Shop/Watch- Band-.md",
		6:  "Shop/watch- band- (2).md",
		7:  "Shop/Parent.md",
		8:  "Shop/Parent/Child.md",
		10: "Root note.md",
		11: "Orphan.md",
		14: "imported.md",
		15: "README.md",
	}
	for id, want := range wantDocs {
		if got := plan.docPaths[id]; got != want {
			t.Errorf("doc %d: got %q, want %q", id, got, want)
		}
	}

	folders := strings.Join(plan.Folders, ",")
	for _, want := range []string{"Shop", "Learn", "Learn/Google", "Shop/Parent", "Empty", "learn (2)", "_attachments"} {
		if !strings.Contains(","+folders+",", ","+want+",") {
			t.Errorf("missing folder %q in %v", want, plan.Folders)
		}
	}
	if len(plan.Attachments) != 1 || plan.Attachments[0].Path != "_attachments/shot.png" {
		t.Fatalf("unexpected attachments: %+v", plan.Attachments)
	}

	withoutAttachments := buildExportPlan(nodes, false, ".md")
	if len(withoutAttachments.Attachments) != 0 {
		t.Errorf("attachments exported while disabled")
	}
}

func TestBuildExportPlanParentCycles(t *testing.T) {
	nodes := []*models.Node{
		{Id: 100, Name: "A", Role: roleWorkspace, ParentId: idPtr(101)},
		{Id: 101, Name: "B", Role: roleDocument, ParentId: idPtr(100)},
		{Id: 102, Name: "C", Role: roleDocument, ParentId: idPtr(102)},
	}

	plan := buildExportPlan(nodes, false, ".md")

	if len(plan.Documents) != 2 {
		t.Fatalf("got %d documents, want 2", len(plan.Documents))
	}
	if got := plan.docPaths[101]; got != "A/B.md" {
		t.Errorf("cycle doc 101: got %q, want %q", got, "A/B.md")
	}
	if got := plan.docPaths[102]; got != "C.md" {
		t.Errorf("self-parent doc 102: got %q, want %q", got, "C.md")
	}
	folders := "," + strings.Join(plan.Folders, ",") + ","
	if !strings.Contains(folders, ",A,") {
		t.Errorf("missing folder %q in %v", "A", plan.Folders)
	}
}

func TestRewriteLinks(t *testing.T) {
	nodes := []*models.Node{
		{Id: 1, Name: "Work space", Role: roleWorkspace},
		{Id: 2, Name: "Note (draft)", Role: roleDocument, ParentId: idPtr(1)},
		{Id: 3, Name: "Other", Role: roleDocument},
		{Id: 4, Name: "My screenshot.png", Role: roleResource, Metadata: &types.JSONB{"transformed_path": "4.png"}},
		{Id: 5, Name: "Makefile", Role: roleResource, Metadata: &types.JSONB{"transformed_path": "42000"}},
	}
	plan := buildExportPlan(nodes, true, ".md")
	user := types.Snowflake(42)

	content := "![img](https://cdn.example.com/bucket/42/4.png) " +
		"<img src=\"https://cdn.example.com/bucket/42/4.png?response-content-disposition=attachment\"> " +
		"![foreign](https://cdn.example.com/bucket/7/4.png) " +
		"![unknown](https://cdn.example.com/bucket/42/99.png) " +
		"[mk](https://cdn.example.com/bucket/42/42000) " +
		"![rel](/alexandrie/42/4.png) " +
		"<img src=\"/alexandrie/42/4.png?download=1\"> " +
		"![root](/42/4.png) " +
		"![relmk](/alexandrie/42/42000) " +
		"![foreignrel](/alexandrie/7/4.png) " +
		"![proto](//cdn.example.com/bucket/42/4.png) " +
		"[other](/dashboard/docs/3#title) [abs](https://app.example.com/dashboard/docs/3) [missing](/dashboard/docs/77)"

	got := plan.rewriteLinks(content, "Work space/Note (draft).md", user)
	want := "![img](../_attachments/My%20screenshot.png) " +
		"<img src=\"../_attachments/My%20screenshot.png\"> " +
		"![foreign](https://cdn.example.com/bucket/7/4.png) " +
		"![unknown](https://cdn.example.com/bucket/42/99.png) " +
		"[mk](../_attachments/Makefile) " +
		"![rel](../_attachments/My%20screenshot.png) " +
		"<img src=\"../_attachments/My%20screenshot.png\"> " +
		"![root](../_attachments/My%20screenshot.png) " +
		"![relmk](../_attachments/Makefile) " +
		"![foreignrel](/alexandrie/7/4.png) " +
		"![proto](//cdn.example.com/bucket/42/4.png) " +
		"[other](../Other.md#title) [abs](../Other.md) [missing](/dashboard/docs/77)"
	if got != want {
		t.Errorf("rewriteLinks:\n got: %s\nwant: %s", got, want)
	}

	if got := plan.rewriteLinks("[n](/dashboard/docs/2)", "Other.md", user); got != "[n](Work%20space/Note%20%28draft%29.md)" {
		t.Errorf("link into sub folder: %s", got)
	}

	if got := plan.rewriteLinks("[sub](https://example.com/notes/dashboard/docs/3)", "Work space/Note (draft).md", user); got != "[sub](../Other.md)" {
		t.Errorf("subpath doc link: got %q, want %q", got, "[sub](../Other.md)")
	}
}

func TestAttachmentNameResolution(t *testing.T) {
	origPDF := "Quarterly_Financial_Summary_Report_2026_Final_Reviewed_Edition.pdf"
	trunc50 := origPDF[:50]
	tooLongOrig := strings.Repeat("a", 210) + ".pdf"

	nodes := []*models.Node{
		{
			Id:   20,
			Name: trunc50,
			Role: roleResource,
			Metadata: &types.JSONB{
				"original_path":    "/uploads/" + origPDF,
				"transformed_path": "20.pdf",
			},
		},
		{
			Id:   21,
			Name: "Diagram v1.2",
			Role: roleResource,
			Metadata: &types.JSONB{
				"original_path":    "old.png",
				"transformed_path": "13.png",
			},
		},
		{
			Id:   22,
			Name: tooLongOrig[:50],
			Role: roleResource,
			Metadata: &types.JSONB{
				"original_path":    tooLongOrig,
				"transformed_path": "22.pdf",
			},
		},
	}

	plan := buildExportPlan(nodes, true, ".md")
	if len(plan.Attachments) != 3 {
		t.Fatalf("got %d attachments, want 3", len(plan.Attachments))
	}

	if got, want := plan.attachmentPaths["20.pdf"], "_attachments/"+origPDF; got != want {
		t.Errorf("truncated attachment path = %q, want %q", got, want)
	}
	if got, want := plan.attachmentPaths["13.png"], "_attachments/Diagram v1.2.png"; got != want {
		t.Errorf("renamed dotted attachment path = %q, want %q", got, want)
	}
	longPath := plan.attachmentPaths["22.pdf"]
	longBase := strings.TrimPrefix(longPath, "_attachments/")
	if len(longBase) > exportMaxNameBytes || !strings.HasSuffix(longBase, ".pdf") {
		t.Errorf("overlong attachment path = %q (base len %d)", longPath, len(longBase))
	}
}

func TestRewriteNativeInternalLinks(t *testing.T) {
	nodes := []*models.Node{
		{Id: 1, Name: "Work space", Role: roleWorkspace},
		{Id: 726782907684193440, Name: "Architecture Overview", Role: roleDocument, ParentId: idPtr(1)},
		{Id: 726782907684193441, Name: "Doc [v1]", Role: roleDocument},
		{Id: 726782907684193442, Name: "Index", Role: roleDocument, ParentId: idPtr(1)},
		{Id: 726782907684193443, Name: "", Role: roleDocument},
	}
	plan := buildExportPlan(nodes, false, ".md")
	user := types.Snowflake(42)
	fromPath := "Work space/Index.md"

	content := strings.Join([]string{
		"See #726782907684193440 and #726782907684193441.",
		"Untitled: #726782907684193443 and unknown: #726782907684193999.",
		"Inline `#726782907684193440` and `` `#726782907684193441` ``.",
		"Entity &#726782907684193440; and fragment https://example.com/p#726782907684193440.",
		"Other boundaries: ##726782907684193440 word#726782907684193440 file.md#726782907684193440 foo-#726782907684193440 #726782907684193440123.",
		"```md",
		"#726782907684193440",
		"```",
		"~~~",
		"#726782907684193441",
		"~~~",
		"After fence #726782907684193440",
	}, "\n")

	want := strings.Join([]string{
		"See [Architecture Overview](Architecture%20Overview.md) and [Doc \\[v1\\]](../Doc%20%5Bv1%5D.md).",
		"Untitled: [#726782907684193443](../Untitled.md) and unknown: #726782907684193999.",
		"Inline `#726782907684193440` and `` `#726782907684193441` ``.",
		"Entity &#726782907684193440; and fragment https://example.com/p#726782907684193440.",
		"Other boundaries: ##726782907684193440 word#726782907684193440 file.md#726782907684193440 foo-#726782907684193440 #726782907684193440123.",
		"```md",
		"#726782907684193440",
		"```",
		"~~~",
		"#726782907684193441",
		"~~~",
		"After fence [Architecture Overview](Architecture%20Overview.md)",
	}, "\n")

	if got := plan.rewriteLinks(content, fromPath, user); got != want {
		t.Errorf("rewriteNativeInternalLinks:\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestBuildFrontMatter(t *testing.T) {
	n := &models.Node{
		Name:             `Say "hi"`,
		Description:      strPtr("A note"),
		Tags:             strPtr("go, export"),
		CreatedTimestamp: 1796200851747,
		UpdatedTimestamp: 1796201089714,
	}
	got := buildFrontMatter(n)
	want := "---\ntitle: \"Say \\\"hi\\\"\"\ndescription: \"A note\"\ntags: go, export\n" +
		"created: 2026-12-02T08:40:51Z\nupdated: 2026-12-02T08:44:49Z\n---\n\n"
	if got != want {
		t.Errorf("buildFrontMatter:\n got: %q\nwant: %q", got, want)
	}

	crlfTags := buildFrontMatter(&models.Node{Name: "CRLF", Tags: strPtr("go,\r\nexport")})
	wantCRLF := "---\ntitle: \"CRLF\"\ntags: go, export\n---\n\n"
	if crlfTags != wantCRLF {
		t.Errorf("buildFrontMatter CRLF tags:\n got: %q\nwant: %q", crlfTags, wantCRLF)
	}
}

func TestWriteArchive(t *testing.T) {
	nodes := []*models.Node{
		{Id: 1, Name: "Workspace", Role: roleWorkspace},
		{Id: 2, Name: "Note", Role: roleDocument, ParentId: idPtr(1), Content: strPtr("# Hello\n\nSee [other](/dashboard/docs/3)")},
		{Id: 3, Name: "Other", Role: roleDocument, Tags: strPtr("a")},
		{Id: 4, Name: "Empty", Role: roleCategory},
	}
	job := &types.ExportJob{UserID: 42, Options: types.ExportOptions{Format: types.ExportFormatMarkdown, IncludeFrontMatter: true}}
	svc := NewExportService(nil).(*exportService)

	var buf bytes.Buffer
	if err := svc.writeArchive(context.Background(), job, buildExportPlan(nodes, false, ".md"), &buf, nil); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(data)
	}

	for _, name := range []string{"Workspace/", "Empty/", "Workspace/Note.md", "Other.md"} {
		if _, ok := files[name]; !ok {
			t.Errorf("missing %q in archive (have %v)", name, files)
		}
	}
	if note := files["Workspace/Note.md"]; !strings.HasPrefix(note, "---\ntitle: \"Note\"\n") || !strings.HasSuffix(note, "See [other](../Other.md)") {
		t.Errorf("unexpected note content: %q", note)
	}
	if job.Progress != 95 {
		t.Errorf("progress = %d, want 95", job.Progress)
	}
}
