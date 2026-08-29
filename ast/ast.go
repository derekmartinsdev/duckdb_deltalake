package ast

type Node interface {
	nodeMarker()
}

type Program struct {
	Statements []Statement
}

func (p *Program) nodeMarker() {}

type Statement interface {
	Node
	statementMarker()
}

type Section struct {
	Name   string
	Source *Source
	Extracts []*Extract
	Joins  []*Join
	Select *SelectStmt
	Sink   *Sink
}

func (s *Section) nodeMarker()    {}
func (s *Section) statementMarker() {}

type Source struct {
	From   string // "s3", or a section name for derived sources
	Bucket string
	Region string
	Prefix string
	Format string // "delta"
}

type Extract struct {
	Explode   *ExtractExplode
	JsonSelect *JsonSelect
	JsonExtract *JsonExtract
}

type ExtractExplode struct {
	Path  string   // e.g. "message.perAcquisition"
	As    string   // "array"
	Fields []*FieldDef
}

type JsonSelect struct {
	Path   string   // e.g. "message"
	Fields []*FieldDef
}

type JsonExtract struct {
	Path   string   // e.g. "perAcquisition.taxes"
	As     string   // "array"
	Fields []*FieldDef
}

type FieldDef struct {
	Name         string
	Source       string   // e.g. "client.name"
	Alias        string
	DataType     string   // "string", "bigint", "date(YYYY-MM-DD)", "decimal(18,2)"
	ComputedExpr string   // e.g. "quantity * price"
	JsonColumn   string   // json column to extract from (e.g. "message", "exploded")
}

type Join struct {
	Left     string
	Right    string
	LeftAlias  string
	RightAlias string
	Condition *JoinCondition
	JoinType  string // "inner", "left", "right", ""
	Select    *SelectStmt
}

type JoinCondition struct {
	LeftRefs  []string
	RightRefs []string
}

type SelectStmt struct {
	Fields     []SelectField
	Transforms []TransformChain
	Source     string   // optional name for source if select is at section level
}

type SelectField struct {
	Name       string
	Alias      string
	DataType   string
	Transform  *TransformChain
	Function   string // "" or "year"/"month"/"day"
}

type TransformChain struct {
	Steps []TransformStep
	Alias  string
}

type TransformStep struct {
	Type string // "cast", "default", "replace", "prefix", "hash"
	Args []string
}

type Sink struct {
	To          string // "s3"
	Bucket      string
	Region      string
	Prefix      string
	Format      string
	Mode        string // "overwrite", "append", "merge"
	PartitionBy []string
}