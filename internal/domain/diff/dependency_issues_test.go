package diff

import (
	"strings"
	"testing"

	"github.com/mmoehabb/dbdiff/internal/domain/schema"
)

func TestExternalTriggerDependency(t *testing.T) {
	target := fixture()
	target.Name = "news"
	target.Schemas["dbo"].Tables["ArticleViews"].Triggers = map[string]*schema.Trigger{"protect": {Name: "protect", Definition: "old"}}
	source := cloneDB(target)
	issue := schema.DependencyIssue{Schema: "dbo", Object: "protect", Database: "Other", RefSchema: "dbo", RefObject: "Log", Reason: "cross-database reference"}
	target.DependencyIssues = []schema.DependencyIssue{issue, issue}
	p := compareTest(t, source, target)
	if !p.Incomplete || len(p.Omitted) != 1 || !p.BlockedTables[key("dbo", "ArticleViews")] {
		t.Fatalf("unchanged trigger: %+v", p)
	}
	want := "target database \"news\", dbo.protect references Other.dbo.Log (cross-database reference)"
	if p.Omitted[0].Reason != want {
		t.Fatal(p.Omitted)
	}
	strict := &SchemaDiffer{StrictDependencies: true}
	if _, err := strict.Compare(source, target); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("strict error: %v", err)
	}
	source.Schemas["dbo"].Tables["ArticleViews"].Triggers["protect"].Definition = "new"
	source.Schemas["dbo"].Tables["Independent"] = &schema.Table{Name: "Independent", Columns: map[string]*schema.Column{"Id": {Name: "Id", Type: schema.DataType{Kind: schema.TypeInteger}}}}
	p = compareTest(t, source, target)
	p.ApplySafety(true)
	if !p.Incomplete || len(p.SchemaOperations) != 1 || p.SchemaOperations[0].OperationType() != CreateTable {
		t.Fatalf("partial migration: %+v", p)
	}
}

func TestUnresolvedTransitiveDependency(t *testing.T) {
	target := fixture()
	source := cloneDB(target)
	source.DependencyIssues = []schema.DependencyIssue{{Schema: "dbo", Object: "fn", RefObject: "missing", Reason: "unresolved schema or object"}}
	source.Dependencies = []schema.Dependency{{Schema: "dbo", Object: "wrapper", RefSchema: "dbo", RefObject: "fn"}, {Schema: "dbo", Object: "ArticleViews", RefSchema: "dbo", RefObject: "wrapper"}}
	source.Schemas["dbo"].Tables["ArticleViews"].Indexes["IX_ArticleViews_ArticleId"].IsUnique = true
	p := compareTest(t, source, target)
	if !p.Incomplete || len(p.SchemaOperations) != 0 || !strings.Contains(p.Omitted[0].Reason, "<unknown>.missing") {
		t.Fatalf("unsafe index rebuild: %+v", p)
	}
}
