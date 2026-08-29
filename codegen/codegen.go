package codegen

import (
	"fmt"
	"strings"

	"github.com/derekmartinsdev/duckdb_deltalake/ast"
)

func Generate(prog *ast.Program) string {
	var b strings.Builder

	b.WriteString("from pyspark.sql import SparkSession\n")
	b.WriteString("import pyspark.sql.functions as F\n\n\n")
	b.WriteString("spark = SparkSession.builder.appName(\"job\").getOrCreate()\n\n")

	for _, stmt := range prog.Statements {
		sec, ok := stmt.(*ast.Section)
		if !ok {
			continue
		}
		generateSection(&b, sec)
	}

	return b.String()
}

func generateSection(b *strings.Builder, sec *ast.Section) {
	varName := "df_" + sec.Name

	if sec.Source != nil {
		src := sec.Source
		if src.From == "s3" {
			fmt.Fprintf(b, "%s = spark.read.format(%q).load(%q)\n",
				varName, src.Format, "s3://"+src.Bucket+"/"+src.Prefix)
		} else if src.From != "" {
			fmt.Fprintf(b, "%s = df_%s\n", varName, src.From)
		}
	}

	for _, ext := range sec.Extracts {
		if ext.JsonSelect != nil {
			generateJsonSelect(b, varName, ext.JsonSelect)
		}
		if ext.Explode != nil {
			generateExplode(b, varName, ext.Explode)
		}
		if ext.JsonExtract != nil {
			generateJsonExtract(b, varName, ext.JsonExtract)
		}
	}

	for _, join := range sec.Joins {
		generateJoin(b, varName, join)
	}

	if sec.Select != nil && len(sec.Select.Fields) > 0 {
		generateSelect(b, varName, sec.Select)
	}

	if sec.Sink != nil {
		generateSink(b, varName, sec.Sink)
	}

	b.WriteString("\n")
}

func generateJsonSelect(b *strings.Builder, varName string, js *ast.JsonSelect) {
	fields := buildFieldExprs(js.Fields, js.Path)
	if len(fields) == 0 {
		fmt.Fprintf(b, "%s = %s.select(F.col(%q))\n", varName, varName, js.Path+".*")
		return
	}
	fmt.Fprintf(b, "%s = %s.select(\n", varName, varName)
	for i, f := range fields {
		comma := ","
		if i == len(fields)-1 {
			comma = ""
		}
		fmt.Fprintf(b, "    %s%s\n", f, comma)
	}
	b.WriteString(")\n")
}

func generateExplode(b *strings.Builder, varName string, ex *ast.ExtractExplode) {
	fmt.Fprintf(b, "%s = %s.withColumn(\"exploded\", F.explode(%q)).select(\"exploded.*\")\n",
		varName, varName, ex.Path)
	fields := buildFieldExprs(ex.Fields, "")
	if len(fields) > 0 {
		fmt.Fprintf(b, "%s = %s.select(\n", varName, varName)
		for i, f := range fields {
			comma := ","
			if i == len(fields)-1 {
				comma = ""
			}
			fmt.Fprintf(b, "    %s%s\n", f, comma)
		}
		b.WriteString(")\n")
	}
}

func buildFieldExprs(fields []*ast.FieldDef, prefix string) []string {
	var exprs []string
	for _, f := range fields {
		expr := buildFieldExpr(f, prefix)
		exprs = append(exprs, expr)
	}
	return exprs
}

func buildFieldExpr(f *ast.FieldDef, prefix string) string {
	colRef := f.Name
	if f.Source != "" {
		colRef = f.Source
	} else if prefix != "" {
		colRef = prefix + "." + f.Name
	}
	alias := f.Name
	if f.Alias != "" {
		alias = f.Alias
	}
	expr := fmt.Sprintf("F.col(%q).alias(%q)", colRef, alias)
	if f.DataType != "" {
		expr += fmt.Sprintf(".cast(%q)", f.DataType)
	}
	return expr
}

func generateJsonExtract(b *strings.Builder, varName string, je *ast.JsonExtract) {
	fmt.Fprintf(b, "%s = %s.withColumn(\"exploded\", F.explode(%q)).select(\"exploded.*\")\n",
		varName, varName, je.Path)
	fields := buildFieldExprs(je.Fields, "")
	if len(fields) > 0 {
		fmt.Fprintf(b, "%s = %s.select(\n", varName, varName)
		for i, f := range fields {
			comma := ","
			if i == len(fields)-1 {
				comma = ""
			}
			fmt.Fprintf(b, "    %s%s\n", f, comma)
		}
		b.WriteString(")\n")
	}
}

func generateSelect(b *strings.Builder, varName string, sel *ast.SelectStmt) {
	if len(sel.Fields) == 0 {
		return
	}
	fmt.Fprintf(b, "%s = %s.select(\n", varName, varName)
	for i, f := range sel.Fields {
		comma := ","
		if i == len(sel.Fields)-1 {
			comma = ""
		}
		expr := fmt.Sprintf("F.col(%q)", f.Name)
		if f.DataType != "" {
			expr += fmt.Sprintf(".cast(%q)", f.DataType)
		}
		alias := f.Name
		if f.Alias != "" {
			alias = f.Alias
		}
		fmt.Fprintf(b, "    %s.alias(%q)%s\n", expr, alias, comma)
	}
	b.WriteString(")\n")
}

func generateJoin(b *strings.Builder, varName string, join *ast.Join) {
	joinType := "inner"
	if join.JoinType != "" {
		joinType = join.JoinType
	}
	rightDF := "df_" + join.Right
	leftAlias := join.LeftAlias
	if leftAlias == "" {
		leftAlias = join.Left
	}
	rightAlias := join.RightAlias
	if rightAlias == "" {
		rightAlias = join.Right
	}

	var condParts []string
	if join.Condition != nil {
		for i, leftRef := range join.Condition.LeftRefs {
			if i >= len(join.Condition.RightRefs) {
				break
			}
			rightRef := join.Condition.RightRefs[i]
			condParts = append(condParts,
				fmt.Sprintf("F.col(%q) == F.col(%q)", 				leftRef, rightRef))
		}
	}

	condition := strings.Join(condParts, " & ")
	if condition == "" {
		condition = "F.lit(True)"
	}

	fmt.Fprintf(b, "%s = %s.alias(%q).join(%s.alias(%q), %s, %q)\n",
		varName, varName, leftAlias, rightDF, rightAlias, condition, joinType)

	if join.Select != nil && len(join.Select.Fields) > 0 {
		generateSelect(b, varName, join.Select)
	}
}

func generateSink(b *strings.Builder, varName string, sink *ast.Sink) {
	mode := sink.Mode
	if mode == "" {
		mode = "overwrite"
	}

	var partitionClause string
	if len(sink.PartitionBy) > 0 {
		parts := make([]string, len(sink.PartitionBy))
		for i, p := range sink.PartitionBy {
			parts[i] = fmt.Sprintf("%q", p)
	}
		partitionClause = ".partitionBy(" + strings.Join(parts, ",") + ")"
	}

	fmt.Fprintf(b, "%s.write.format(%q).mode(%q)%s.save(%q)\n",
		varName, sink.Format, mode, partitionClause, "s3://"+sink.Bucket+"/"+sink.Prefix)
}