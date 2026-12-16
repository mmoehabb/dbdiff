package schema

// Database represents the highest level in the domain model.
type Database struct {
	Unsupported        []string
	DependencyIssues   []DependencyIssue
	Features           []ObjectFeature
	Dependencies       []Dependency
	Name               string
	Schemas            map[string]*Schema
	PartitionFunctions map[string]*PartitionFunction
	ExtendedProperties map[string]PropertyValue
}

// Schema represents a namespace within a database.
type Schema struct {
	Name               string
	Tables             map[string]*Table
	Views              map[string]*View
	Procedures         map[string]*Procedure
	Functions          map[string]*Function
	Synonyms           map[string]*Synonym
	Sequences          map[string]*Sequence
	PartitionSchemes   map[string]*PartitionScheme
	ExtendedProperties map[string]PropertyValue
}

// Dependency records a schema-qualified dependency reported by the database.
type Dependency struct {
	Schema, Object, RefSchema, RefObject string
	SchemaBound                          bool
	ReferencingType                      string // SQL Server object kind, such as SP for a security policy.
}

// ObjectFeature scopes unsupported standalone objects to their owning namespace.
type ObjectFeature struct {
	Schema  string
	Object  string
	Feature Feature
}

// DependencyIssue identifies a catalog reference outside the local dependency graph.
type DependencyIssue struct {
	Schema, Object, Server, Database, RefSchema, RefObject, Reason string
}
