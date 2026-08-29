package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	IDENT  = "IDENT"
	INT    = "INT"
	FLOAT  = "FLOAT"
	STRING = "STRING"

	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	ASTERISK = "*"
	SLASH    = "/"
	PIPE     = "|"
	COMMA    = ","
	DOT      = "."
	LPAREN   = "("
	RPAREN   = ")"
	COLON    = ":"
	ARROW    = "->"

	FROM     = "FROM"
	S3       = "S3"
	EXTRACT  = "EXTRACT"
	SELECT   = "SELECT"
	EXPLODE  = "EXPLODE"
	AS       = "AS"
	JSON     = "JSON"
	BUCKET   = "BUCKET"
	REGION   = "REGION"
	PREFIX   = "PREFIX"
	FORMAT   = "FORMAT"
	DELTA    = "DELTA"
	TRANSFORM = "TRANSFORM"
	TO        = "TO"
	MODE      = "MODE"
	OVERWRITE = "OVERWRITE"
	APPEND    = "APPEND"
	MERGE     = "MERGE"
	PARTITIONED = "PARTITIONED"
	BY        = "BY"
	YEAR      = "YEAR"
	MONTH     = "MONTH"
	DAY       = "DAY"
	JOIN      = "/\\"
	ARRAY     = "ARRAY"
	LEFT      = "LEFT"

	STRING_TYPE   = "STRING_TYPE"
	BIGINT_TYPE   = "BIGINT_TYPE"
	DECIMAL_TYPE  = "DECIMAL_TYPE"
	DATE_TYPE     = "DATE_TYPE"

	LBRACE = "{"
	RBRACE = "}"
	LBRACK = "["
	RBRACK = "]"
)

var keywords = map[string]TokenType{
	"from":        FROM,
	"s3":          S3,
	"extract":     EXTRACT,
	"select":      SELECT,
	"explode":     EXPLODE,
	"as":          AS,
	"json":        JSON,
	"bucket":      BUCKET,
	"region":      REGION,
	"prefix":      PREFIX,
	"format":      FORMAT,
	"delta":       DELTA,
	"transform":   TRANSFORM,
	"to":          TO,
	"mode":        MODE,
	"overwrite":   OVERWRITE,
	"append":      APPEND,
	"merge":       MERGE,
	"partitioned": PARTITIONED,
	"by":          BY,
	"year":        YEAR,
	"month":       MONTH,
	"day":         DAY,
	"array":       ARRAY,
	"left":        LEFT,
	"string":      STRING_TYPE,
	"bigint":      BIGINT_TYPE,
	"decimal":     DECIMAL_TYPE,
	"date":        DATE_TYPE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}