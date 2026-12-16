package diff

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mmoehabb/dbdiff/internal/domain/schema"
)

func (p *MigrationPlan) reportDependencies(source, target *schema.Database, strict bool) error {
	var messages []string
	for side, db := range []*schema.Database{source, target} {
		for _, i := range db.DependencyIssues {
			label := []string{"source", "target"}[side]
			parts := []string{i.Server, i.Database, i.RefSchema, i.RefObject}
			if i.Server == "" {
				parts = parts[1:]
				if i.Database == "" {
					parts = parts[1:]
				}
			}
			for j, name := range parts {
				if name == "" {
					parts[j] = "<unknown>"
				}
			}
			messages = append(messages, fmt.Sprintf("%s database %q, %s.%s references %s (%s)", label, db.Name, i.Schema, i.Object, strings.Join(parts, "."), i.Reason))
		}
	}
	if len(messages) == 0 {
		return nil
	}
	slices.Sort(messages)
	messages = slices.Compact(messages)
	if strict {
		return fmt.Errorf("incomplete dependency metadata: %s", strings.Join(messages, "; "))
	}
	for idx, msg := range messages {
		p.Omitted = append(p.Omitted, Diagnostic{ID: fmt.Sprintf("dependency:%d", idx+1), Reason: msg})
	}
	p.Incomplete = true
	return nil
}

// Follow catalog edges through unchanged objects too. A trigger can execute
// during data sync even when no operation on the trigger itself is planned.
func (p *MigrationPlan) blockDependencyIssues(source, target *schema.Database, blocked map[string]string) {
	if len(source.DependencyIssues)+len(target.DependencyIssues) == 0 {
		return
	}
	consumers := map[tableRef][]tableRef{}
	var queue []tableRef
	for _, db := range []*schema.Database{source, target} {
		for _, i := range db.DependencyIssues {
			queue = append(queue, tableRef{i.Schema, i.Object})
		}
		for _, d := range db.Dependencies {
			ref := tableRef{d.RefSchema, d.RefObject}
			consumers[ref] = append(consumers[ref], tableRef{d.Schema, d.Object})
		}
		for sn, s := range db.Schemas {
			for tn, t := range s.Tables {
				for tr := range t.Triggers {
					ref := tableRef{sn, tr}
					consumers[ref] = append(consumers[ref], tableRef{sn, tn})
				}
			}
		}
	}
	seen := map[tableRef]bool{}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if seen[r] {
			continue
		}
		seen[r] = true
		queue = append(queue, consumers[r]...)
		if tableAt(source, r.Schema, r.Name) != nil || tableAt(target, r.Schema, r.Name) != nil {
			p.BlockedTables[key(r.Schema, r.Name)] = true
		}
	}
	for _, op := range p.SchemaOperations {
		sn, tn := Scope(op)
		switch o := op.(type) {
		case AddExtendedPropertyOperation:
			tn = o.Level.Level1Name
		case AlterExtendedPropertyOperation:
			tn = o.Level.Level1Name
		case DropExtendedPropertyOperation:
			tn = o.Level.Level1Name
		}
		for r := range seen {
			if sn == r.Schema && (tn == r.Name || op.OperationType() == DropSchema || matchesObject(op, sn, r.Name)) {
				blocked[p.Step(op).GroupID] = "affected by unresolved or external dependency"
				break
			}
		}
	}
}
