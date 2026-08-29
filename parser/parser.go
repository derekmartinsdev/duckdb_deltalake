package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/derekmartinsdev/duckdb_deltalake/ast"
	"github.com/derekmartinsdev/duckdb_deltalake/lexer"
	"github.com/derekmartinsdev/duckdb_deltalake/token"
)

type Parser struct {
	l         *lexer.Lexer
	curToken  token.Token
	peekToken token.Token
	errors    []string
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, errors: []string{}}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) Errors() []string {
	return p.errors
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{Definitions: []ast.Definition{}}

	for p.curToken.Type != token.EOF {
		def := p.parseDefinition()
		if def != nil {
			program.Definitions = append(program.Definitions, def)
		}
		p.nextToken()
	}

	return program
}

func (p *Parser) parseDefinition() ast.Definition {
	if p.curToken.Type == token.IDENT {
		name := p.curToken.Literal
		p.nextToken()

		if p.curToken.Type == token.FROM {
			return p.parseSourceDefinition(name)
		}

		if p.curToken.Type == token.DOT {
			return p.parseJoinDefinition(name)
		}

		if p.curToken.Type == token.ASSIGN {
			return p.parseJoinDefinition(name)
		}
	}

	return nil
}

func (p *Parser) parseSourceDefinition(name string) *ast.SourceDefinition {
	def := &ast.SourceDefinition{
		Token:    token.Token{Type: token.IDENT, Literal: name},
		Name:     name,
		Extracts: []ast.ExtractBlock{},
	}

	if !p.expectPeek(token.S3) {
		return nil
	}
	def.FromS3 = p.parseS3Source()

	for p.peekTokenIs(token.EXTRACT) {
		p.nextToken()
		extract := p.parseExtractBlock()
		def.Extracts = append(def.Extracts, extract)
	}

	return def
}

func (p *Parser) parseS3Source() ast.S3Source {
	src := ast.S3Source{}
	p.nextToken()

	for p.curToken.Type != token.EXTRACT && p.curToken.Type != token.IDENT && p.curToken.Type != token.EOF {
		switch p.curToken.Type {
		case token.BUCKET:
			p.nextToken()
			src.Bucket = p.curToken.Literal
		case token.REGION:
			p.nextToken()
			src.Region = p.curToken.Literal
		case token.PREFIX:
			p.nextToken()
			src.Prefix = p.curToken.Literal
		case token.FORMAT:
			p.nextToken()
			src.Format = p.curToken.Literal
		}
		p.nextToken()
	}

	return src
}

func (p *Parser) parseExtractBlock() ast.ExtractBlock {
	block := ast.ExtractBlock{Token: p.curToken}

	if !p.expectPeek(token.JSON) {
		return block
	}

	p.nextToken()
	switch p.curToken.Type {
	case token.SELECT:
		block.Type = ast.ExtractSelect
		p.nextToken()
		block.SelectPath = p.curToken.Literal
	case token.EXPLODE:
		block.Type = ast.ExtractExplode
		p.nextToken()
		block.ExplodePath = p.curToken.Literal
		p.nextToken()
		if p.curTokenIs(token.ARRAY) {
			p.nextToken()
		}
		block.ExplodeAlias = p.curToken.Literal
	case token.EXTRACT:
		block.Type = ast.ExtractExtract
		p.nextToken()
		block.ExplodeAlias = p.curToken.Literal + "." + p.parseIdentifier()
	}

	p.nextToken()
	block.Fields = p.parseFieldList()

	return block
}

func (p *Parser) parseIdentifier() string {
	parts := []string{p.curToken.Literal}
	for p.peekTokenIs(token.DOT) {
		p.nextToken()
		p.nextToken()
		parts = append(parts, p.curToken.Literal)
	}
	return strings.Join(parts, ".")
}

func (p *Parser) parseFieldList() []ast.FieldDef {
	fields := []ast.FieldDef{}

	for p.curTokenIs(token.IDENT) || p.curTokenIs(token.IDENT) {
		if p.curToken.Type == token.EXTRACT || p.curToken.Type == token.IDENT {
			field := p.parseField()
			if field != nil {
				fields = append(fields, *field)
			}
		} else {
			break
		}
	}

	return fields
}

func (p *Parser) parseField() *ast.FieldDef {
	field := &ast.FieldDef{}

	if p.peekTokenIs(token.ASTERISK) {
		p.nextToken()
		field.Expression = &ast.InfixExpression{
			Token: p.curToken,
			Left:  &ast.Identifier{Token: token.Token{Type: token.IDENT, Literal: ""}},
		}
		p.nextToken()
		field.Expression = p.parseExpression(LOWEST)
		field.Alias = p.curToken.Literal
	} else {
		field.SourcePath = p.curToken.Literal
		p.nextToken()

		if p.curToken.Type == token.IDENT {
			field.Alias = p.curToken.Literal
			p.nextToken()
		} else {
			field.Alias = field.SourcePath
		}
	}

	field.FieldType = p.curToken.Literal

	return field
}

func (p *Parser) parseJoinDefinition(name string) *ast.JoinDefinition {
	def := &ast.JoinDefinition{
		Token:      token.Token{Type: token.IDENT, Literal: name},
		Name:       name,
		Left:       name,
		Conditions: []ast.JoinCondition{},
		Selects:    []ast.SelectField{},
		Transforms: []ast.TransformDef{},
	}

	if p.curTokenIs(token.DOT) {
		def.Left = p.parseQualifiedName(name)
		p.nextToken()
	} else if p.curTokenIs(token.ASSIGN) {
		def.Left = name
		p.nextToken()
		leftName := p.curToken.Literal
		p.nextToken()

		if p.curTokenIs(token.LPAREN) {
			p.nextToken()
			def.LeftAlias = p.curToken.Literal
			p.nextToken()
			if p.curTokenIs(token.RPAREN) {
				p.nextToken()
			}
		}
		def.Left = leftName
	} else {
		p.nextToken()
		leftName := p.curToken.Literal
		p.nextToken()
		if p.curTokenIs(token.LPAREN) {
			p.nextToken()
			def.LeftAlias = p.curToken.Literal
			p.nextToken()
			if p.curTokenIs(token.RPAREN) {
				p.nextToken()
			}
		}
		def.Left = leftName
	}

	if !p.expectPeek(token.JOIN) {
		return nil
	}

	p.nextToken()
	def.Right = p.curToken.Literal
	p.nextToken()

	if p.curTokenIs(token.LPAREN) {
		p.nextToken()
		def.RightAlias = p.curToken.Literal
		p.nextToken()
		if p.curTokenIs(token.RPAREN) {
			p.nextToken()
		}
	}

	if !p.expectPeek(token.ARROW) {
		return nil
	}

	p.nextToken()

	if p.curTokenIs(token.LPAREN) {
		p.nextToken()
	}

	for {
		cond := p.parseJoinCondition()
		def.Conditions = append(def.Conditions, cond)
		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
		p.nextToken()
	}

	if p.curTokenIs(token.RPAREN) {
		p.nextToken()
	}

	if p.curTokenIs(token.COMMA) {
		if p.peekTokenIs(token.LEFT) {
			p.nextToken()
			def.LeftJoin = true
			p.nextToken()
		}
	}

	for {
		switch {
		case p.curTokenIs(token.SELECT):
			p.nextToken()
			def.Selects = p.parseSelectList(def)
		case p.curTokenIs(token.TRANSFORM):
			p.nextToken()
			def.Transforms = append(def.Transforms, p.parseTransformDef())
		case p.curTokenIs(token.TO):
			p.nextToken()
			def.Output = p.parseOutputDef()
		default:
			return def
		}
	}
}

func (p *Parser) parseQualifiedName(first string) string {
	parts := []string{first}
	for p.curTokenIs(token.DOT) || p.curTokenIs(token.IDENT) {
		if p.curTokenIs(token.DOT) {
			p.nextToken()
			parts = append(parts, p.curToken.Literal)
			p.nextToken()
		} else {
			parts = append(parts, p.curToken.Literal)
			p.nextToken()
		}
	}
	return strings.Join(parts, ".")
}

func (p *Parser) parseJoinCondition() ast.JoinCondition {
	cond := ast.JoinCondition{}

	leftParts := []string{p.curToken.Literal}
	p.nextToken()
	for p.curTokenIs(token.DOT) {
		p.nextToken()
		leftParts = append(leftParts, p.curToken.Literal)
		p.nextToken()
	}
	cond.LeftField = strings.Join(leftParts, ".")

	cond.Operator = p.curToken.Literal
	p.nextToken()

	rightParts := []string{p.curToken.Literal}
	p.nextToken()
	for p.curTokenIs(token.DOT) {
		p.nextToken()
		rightParts = append(rightParts, p.curToken.Literal)
		p.nextToken()
	}
	cond.RightField = strings.Join(rightParts, ".")

	return cond
}

func (p *Parser) parseSelectList(def *ast.JoinDefinition) []ast.SelectField {
	fields := []ast.SelectField{}

	for {
		if p.curToken.Type == token.TRANSFORM || p.curToken.Type == token.TO ||
			p.curToken.Type == token.EOF || p.curTokenIs(token.IDENT) && p.peekTokenIs(token.ASSIGN) {
			break
		}

		if p.curToken.Type == token.IDENT && !p.peekTokenIs(token.DOT) && !p.peekTokenIs(token.COMMA) {
			break
		}

		field := p.parseSelectField(def)
		fields = append(fields, field)

		if !p.peekTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
		p.nextToken()
	}

	return fields
}

func (p *Parser) parseSelectField(def *ast.JoinDefinition) ast.SelectField {
	field := ast.SelectField{}

	parts := []string{p.curToken.Literal}
	p.nextToken()
	for p.curTokenIs(token.DOT) {
		p.nextToken()
		parts = append(parts, p.curToken.Literal)
		p.nextToken()
	}

	if len(parts) == 1 {
		field.SourceField = &ast.QualifiedName{Field: parts[0]}
	} else if len(parts) >= 2 {
		field.SourceField = &ast.QualifiedName{
			Source: parts[0],
			Field:  strings.Join(parts[1:], "."),
		}
	}

	if p.curToken.Type == token.IDENT {
		field.Alias = p.curToken.Literal
		p.nextToken()
	} else {
		field.Alias = field.SourceField.Field
	}

	if p.curTokenIs(token.COMMA) || p.curTokenIs(token.TRANSFORM) || p.curTokenIs(token.TO) {
		return field
	}

	field.FieldType = p.curToken.Literal

	return field
}

func (p *Parser) parseTransformDef() ast.TransformDef {
	td := ast.TransformDef{}

	name := p.curToken.Literal
	td.Name = name

	if !p.expectPeek(token.ASSIGN) {
		return td
	}

	p.nextToken()
	initial := p.parseTransformStep()
	td.Steps = append(td.Steps, initial)

	for p.peekTokenIs(token.PIPE) {
		p.nextToken()
		p.nextToken()
		step := p.parseTransformStep()
		td.Steps = append(td.Steps, step)
	}

	return td
}

func (p *Parser) parseTransformStep() ast.TransformStep {
	switch {
	case p.curTokenIs(token.IDENT) && p.curToken.Literal == "default":
		p.nextToken()
		if !p.curTokenIs(token.LPAREN) {
			break
		}
		p.nextToken()
		val := p.curToken.Literal
		p.nextToken()
		fieldType := ""
		if !p.curTokenIs(token.RPAREN) {
			fieldType = p.curToken.Literal
			p.nextToken()
		}
		p.nextToken()
		return &ast.TransformDefault{
			Token:     token.Token{Type: token.IDENT, Literal: "default"},
			Value:     val,
			FieldType: fieldType,
		}
	case p.curTokenIs(token.IDENT) && p.curToken.Literal == "cast":
		p.nextToken()
		fieldType := p.curToken.Literal
		return &ast.TransformCast{
			Token:     token.Token{Type: token.IDENT, Literal: "cast"},
			FieldType: fieldType,
		}
	case p.curTokenIs(token.IDENT) && p.curToken.Literal == "replace":
		p.nextToken()
		if !p.curTokenIs(token.LPAREN) {
			break
		}
		p.nextToken()
		old := p.curToken.Literal
		p.nextToken()
		if !p.curTokenIs(token.COMMA) {
			break
		}
		p.nextToken()
		newVal := p.curToken.Literal
		p.nextToken()
		if p.curTokenIs(token.RPAREN) {
			p.nextToken()
		}
		return &ast.TransformReplace{
			Token: token.Token{Type: token.IDENT, Literal: "replace"},
			Old:   old,
			New:   newVal,
		}
	case p.curTokenIs(token.IDENT) && p.curToken.Literal == "prefix":
		p.nextToken()
		if !p.curTokenIs(token.LPAREN) {
			break
		}
		p.nextToken()
		prefix := p.curToken.Literal
		p.nextToken()
		if p.curTokenIs(token.RPAREN) {
			p.nextToken()
		}
		return &ast.TransformPrefix{
			Token:  token.Token{Type: token.IDENT, Literal: "prefix"},
			Prefix: prefix,
		}
	case p.curTokenIs(token.IDENT) && p.curToken.Literal == "hash":
		p.nextToken()
		if p.curTokenIs(token.LPAREN) {
			p.nextToken()
		}
		if p.curTokenIs(token.RPAREN) {
			p.nextToken()
		}
		return &ast.TransformHash{
			Token: token.Token{Type: token.IDENT, Literal: "hash"},
		}
	default:
		expr := p.parseExpression(LOWEST)
		return &ast.TransformExpression{
			Token:      token.Token{Type: token.IDENT, Literal: "expr"},
			Expression: expr,
		}
	}

	expr := p.parseExpression(LOWEST)
	return &ast.TransformExpression{
		Token:      token.Token{Type: token.IDENT, Literal: "expr"},
		Expression: expr,
	}
}

func (p *Parser) parseOutputDef() *ast.OutputDef {
	out := &ast.OutputDef{PartitionedBy: []string{}}

	if p.curToken.Type == token.S3 {
		p.nextToken()
	}

	for p.curToken.Type != token.EOF && p.curToken.Type != token.PARTITIONED {
		switch p.curToken.Type {
		case token.BUCKET:
			p.nextToken()
			out.Bucket = p.curToken.Literal
		case token.REGION:
			p.nextToken()
			out.Region = p.curToken.Literal
		case token.PREFIX:
			p.nextToken()
			out.Prefix = p.curToken.Literal
		case token.FORMAT:
			p.nextToken()
			out.Format = p.curToken.Literal
		case token.MODE:
			p.nextToken()
			out.Mode = p.curToken.Literal
		}
		p.nextToken()
	}

	if p.curTokenIs(token.PARTITIONED) {
		if !p.expectPeek(token.BY) {
			return out
		}
		p.nextToken()
		for {
			out.PartitionedBy = append(out.PartitionedBy, p.curToken.Literal)
			if !p.peekTokenIs(token.COMMA) {
				break
			}
			p.nextToken()
			p.nextToken()
		}
		p.nextToken()
	}

	return out
}

const (
	_ int = iota
	LOWEST
	SUM
	PRODUCT
	PREFIX
	CALL
)

var precedences = map[token.TokenType]int{
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.ASTERISK: PRODUCT,
	token.SLASH:    PRODUCT,
	token.LPAREN:   CALL,
	token.DOT:      CALL,
}

func (p *Parser) parseExpression(precedence int) ast.Expression {
	var leftExp ast.Expression

	switch p.curToken.Type {
	case token.INT:
		val, _ := strconv.ParseInt(p.curToken.Literal, 10, 64)
		leftExp = &ast.IntegerLiteral{Token: p.curToken, Value: val}
	case token.FLOAT:
		val, _ := strconv.ParseFloat(p.curToken.Literal, 64)
		leftExp = &ast.FloatLiteral{Token: p.curToken, Value: val}
	case token.STRING:
		leftExp = &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal}
	case token.IDENT:
		if p.peekTokenIs(token.LPAREN) {
			leftExp = p.parseCallExpression()
		} else if p.peekTokenIs(token.DOT) {
			leftExp = p.parseQualifiedRef()
		} else {
			leftExp = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal}
		}
	default:
		return nil
	}

	for !p.peekTokenIs(token.COMMA) && !p.peekTokenIs(token.RPAREN) && precedence < p.peekPrecedence() {
		switch p.peekToken.Type {
		case token.PLUS, token.MINUS, token.ASTERISK, token.SLASH:
			p.nextToken()
			leftExp = p.parseInfixExpression(leftExp)
		case token.DOT:
			p.nextToken()
			leftExp = p.parseQualifiedRefFromIdent(leftExp.(*ast.Identifier))
		default:
			return leftExp
		}
	}

	return leftExp
}

func (p *Parser) parseInfixExpression(left ast.Expression) *ast.InfixExpression {
	expr := &ast.InfixExpression{
		Token:    p.curToken,
		Left:     left,
		Operator: p.curToken.Literal,
	}
	precedence := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(precedence)
	return expr
}

func (p *Parser) parseQualifiedRef() ast.Expression {
	source := p.curToken.Literal
	p.nextToken()
	p.nextToken()
	return &ast.QualifiedRef{
		Token:  token.Token{Type: token.IDENT, Literal: source + "." + p.curToken.Literal},
		Source: source,
		Field:  p.curToken.Literal,
	}
}

func (p *Parser) parseQualifiedRefFromIdent(ident *ast.Identifier) ast.Expression {
	p.nextToken()
	field := p.curToken.Literal
	return &ast.QualifiedRef{
		Token:  token.Token{Type: token.IDENT, Literal: ident.Value + "." + field},
		Source: ident.Value,
		Field:  field,
	}
}

func (p *Parser) parseCallExpression() ast.Expression {
	expr := &ast.CallExpression{
		Token:    p.curToken,
		Function: p.curToken.Literal,
	}

	p.nextToken()
	p.nextToken()

	for !p.curTokenIs(token.RPAREN) {
		arg := p.parseExpression(LOWEST)
		if arg != nil {
			expr.Arguments = append(expr.Arguments, arg)
		}
		if p.peekTokenIs(token.COMMA) {
			p.nextToken()
			p.nextToken()
		} else {
			break
		}
	}

	return expr
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("linha %d, col %d: esperava %q, mas encontrou %q (%q)",
		p.peekToken.Line, p.peekToken.Column, t, p.peekToken.Type, p.peekToken.Literal)
	p.errors = append(p.errors, msg)
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}