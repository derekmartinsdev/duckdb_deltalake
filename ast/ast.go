package ast

import "github.com/derekmartinsdev/duckdb_deltalake/token"

type Node interface {
	TokenLiteral() string
}

type Program struct {
	Definitions []Definition
}

func (p *Program) TokenLiteral() string {
	if len(p.Definitions) > 0 {
		return p.Definitions[0].TokenLiteral()
	}
	return ""
}

type Definition interface {
	Node
	definitionNode()
}

type SourceDefinition struct {
	Token      token.Token
	Name       string
	FromS3     S3Source
	Extracts   []ExtractBlock
}

func (sd *SourceDefinition) TokenLiteral() string { return sd.Token.Literal }
func (sd *SourceDefinition) definitionNode()       {}

type S3Source struct {
	Token  token.Token
	Bucket string
	Region string
	Prefix string
	Format string
}

type ExtractBlock struct {
	Token        token.Token
	Type         ExtractType
	SelectPath   string
	ExplodePath  string
	ExplodeAlias string
	Fields       []FieldDef
}

type ExtractType int

const (
	ExtractSelect  ExtractType = iota
	ExtractExplode
	ExtractExtract
)

type FieldDef struct {
	Token      token.Token
	SourcePath string
	Alias      string
	FieldType  string
	Expression Expression
}

type JoinDefinition struct {
	Token      token.Token
	Name       string
	Left       string
	LeftAlias  string
	Right      string
	RightAlias string
	Conditions []JoinCondition
	LeftJoin   bool
	Selects    []SelectField
	Transforms []TransformDef
	Output     *OutputDef
}

func (jd *JoinDefinition) TokenLiteral() string { return jd.Token.Literal }
func (jd *JoinDefinition) definitionNode()       {}

type JoinCondition struct {
	LeftField  string
	Operator   string
	RightField string
}

type SelectField struct {
	SourceField *QualifiedName
	Alias       string
	FieldType   string
	Expression  Expression
}

type QualifiedName struct {
	Source string
	Field  string
}

type TransformDef struct {
	Name  string
	Steps []TransformStep
}

type TransformStep interface {
	Node
	transformStepNode()
}

type TransformExpression struct {
	Token      token.Token
	Expression Expression
}

func (te *TransformExpression) TokenLiteral() string { return te.Token.Literal }
func (te *TransformExpression) transformStepNode()    {}

type TransformDefault struct {
	Token     token.Token
	Value     string
	FieldType string
}

func (td *TransformDefault) TokenLiteral() string { return td.Token.Literal }
func (td *TransformDefault) transformStepNode()    {}

type TransformCast struct {
	Token     token.Token
	FieldType string
}

func (tc *TransformCast) TokenLiteral() string { return tc.Token.Literal }
func (tc *TransformCast) transformStepNode()    {}

type TransformReplace struct {
	Token token.Token
	Old   string
	New   string
}

func (tr *TransformReplace) TokenLiteral() string { return tr.Token.Literal }
func (tr *TransformReplace) transformStepNode()    {}

type TransformPrefix struct {
	Token  token.Token
	Prefix string
}

func (tp *TransformPrefix) TokenLiteral() string { return tp.Token.Literal }
func (tp *TransformPrefix) transformStepNode()    {}

type TransformHash struct {
	Token token.Token
}

func (th *TransformHash) TokenLiteral() string { return th.Token.Literal }
func (th *TransformHash) transformStepNode()    {}

type OutputDef struct {
	Token         token.Token
	Bucket        string
	Region        string
	Prefix        string
	Format        string
	Mode          string
	PartitionedBy []string
}

type Expression interface {
	Node
	expressionNode()
}

type InfixExpression struct {
	Token    token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) expressionNode()       {}

type PrefixExpression struct {
	Token    token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) expressionNode()       {}

type CallExpression struct {
	Token     token.Token
	Function  string
	Arguments []Expression
}

func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }
func (ce *CallExpression) expressionNode()       {}

type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
func (i *Identifier) expressionNode()       {}

type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) expressionNode()       {}

type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FloatLiteral) expressionNode()       {}

type StringLiteral struct {
	Token token.Token
	Value string
}

func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) expressionNode()       {}

type QualifiedRef struct {
	Token  token.Token
	Source string
	Field  string
}

func (qr *QualifiedRef) TokenLiteral() string { return qr.Token.Literal }
func (qr *QualifiedRef) expressionNode()       {}