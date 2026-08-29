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
	isDerived := false

	if sec.Source != nil {
		src := sec.Source
		if src.From == "s3" {
			fmt.Fprintf(b, "%s = spark.read.format(%q).load(%q)\n",
				varName, src.Format, "s3a://"+src.Bucket+"/"+src.Prefix)
		} else if src.From != "" {
			fmt.Fprintf(b, "%s = df_%s\n", varName, src.From)
			isDerived = true
		}
	}

	explodeCol := ""
	var allFields []*ast.FieldDef
	var jsonCol string

	for _, ext := range sec.Extracts {
		if ext.Explode != nil {
			col, jsonPath := splitExplodePath(ext.Explode.Path)
			explodeCol = "exploded"
			jsonCol = explodeCol
			if isDerived {
				fmt.Fprintf(b, "%s = %s.withColumn(%q, F.explode(F.from_json(F.col(%q), %q))).select(%q)\n",
					varName, varName, explodeCol, col, "array<string>", explodeCol+".*")
			} else {
				fmt.Fprintf(b, "%s = %s.withColumn(%q, F.explode(F.from_json(F.get_json_object(F.col(%q), %q), %q))).select(%q)\n",
					varName, varName, explodeCol, col, jsonPath, "array<string>", explodeCol+".*")
			}
			allFields = append(allFields, ext.Explode.Fields...)
		}
		if ext.JsonSelect != nil {
			if jsonCol == "" {
				jsonCol = ext.JsonSelect.Path
			}
			allFields = append(allFields, ext.JsonSelect.Fields...)
		}
		if ext.JsonExtract != nil {
			col, _ := splitExplodePath(ext.JsonExtract.Path)
			if isDerived {
				col = lastPathPart(ext.JsonExtract.Path)
			}
			explodeCol = "exploded"
			jsonCol = explodeCol
			if isDerived {
				fmt.Fprintf(b, "%s = %s.withColumn(%q, F.explode(F.from_json(F.col(%q), %q))).select(%q)\n",
					varName, varName, explodeCol, col, "array<string>", explodeCol+".*")
			} else {
				_, jsonPath := splitExplodePath(ext.JsonExtract.Path)
				fmt.Fprintf(b, "%s = %s.withColumn(%q, F.explode(F.from_json(F.get_json_object(F.col(%q), %q), %q))).select(%q)\n",
					varName, varName, explodeCol, col, jsonPath, "array<string>", explodeCol+".*")
			}
			allFields = append(allFields, ext.JsonExtract.Fields...)
		}
	}

	if len(allFields) > 0 {
		regular, computed := splitFields(allFields)
		nameMap := buildAliasMap(allFields)

		if len(regular) > 0 {
			fmt.Fprintf(b, "%s = %s.select(\n", varName, varName)
			for i, f := range regular {
				comma := ","
				if i == len(regular)-1 {
					comma = ""
				}
				if isDerived && f.JsonColumn != "exploded" {
					fmt.Fprintf(b, "    %s%s\n", buildDerivedFieldExpr(f), comma)
				} else {
					fmt.Fprintf(b, "    %s%s\n", buildJsonFieldExpr(f, jsonCol), comma)
				}
			}
			b.WriteString(")\n")
		}
		for _, f := range computed {
			emitComputedColumn(b, varName, f, nameMap)
		}
	}

	for _, join := range sec.Joins {
		generateJoin(b, varName, join)
	}

	if sec.Select != nil {
		for _, tc := range sec.Select.Transforms {
			generateTransform(b, varName, &tc)
		}
	}

	if sec.Select != nil && len(sec.Select.Fields) > 0 {
		generateSelect(b, varName, sec.Select)
	}

	if sec.Sink != nil {
		generateSink(b, varName, sec.Sink)
	}

	b.WriteString("\n")
}

func splitFields(fields []*ast.FieldDef) (regular, computed []*ast.FieldDef) {
	for _, f := range fields {
		if f.ComputedExpr != "" {
			computed = append(computed, f)
		} else {
			regular = append(regular, f)
		}
	}
	return
}

func buildAliasMap(fields []*ast.FieldDef) map[string]string {
	m := make(map[string]string)
	for _, f := range fields {
		src := f.Source
		if src == "" {
			src = f.Name
		}
		alias := f.Alias
		if alias == "" {
			alias = f.Name
		}
		m[src] = alias
	}
	return m
}

func emitComputedColumn(b *strings.Builder, varName string, f *ast.FieldDef, nameMap map[string]string) {
	parts := strings.Split(f.ComputedExpr, " * ")
	left := parts[0]
	right := parts[1]
	if a, ok := nameMap[left]; ok {
		left = a
	}
	if a, ok := nameMap[right]; ok {
		right = a
	}
	expr := fmt.Sprintf("(F.col(%q) * F.col(%q))", left, right)
	if f.DataType != "" {
		expr += fmt.Sprintf(".cast(%q)", f.DataType)
	}
	fmt.Fprintf(b, "%s = %s.withColumn(%q, %s)\n", varName, varName, f.Alias, expr)
}

func splitExplodePath(path string) (col, jsonPath string) {
	i := strings.Index(path, ".")
	if i < 0 {
		return path, "$"
	}
	return path[:i], "$." + path[i+1:]
}

func lastPathPart(path string) string {
	i := strings.LastIndex(path, ".")
	if i < 0 {
		return path
	}
	return path[i+1:]
}

func buildDerivedFieldExpr(f *ast.FieldDef) string {
	alias := f.Alias
	if alias == "" {
		alias = f.Name
	}
	expr := fmt.Sprintf("F.col(%q).alias(%q)", f.Name, alias)
	if f.DataType != "" {
		expr += fmt.Sprintf(".cast(%q)", f.DataType)
	}
	return expr
}

func buildJsonFieldExpr(f *ast.FieldDef, jsonCol string) string {
	col := f.JsonColumn
	if col == "" {
		col = jsonCol
	}
	source := f.Source
	if source == "" {
		source = f.Name
	}
	alias := f.Alias
	if alias == "" {
		alias = f.Name
	}
	expr := fmt.Sprintf("F.get_json_object(F.col(%q), %q).alias(%q)", col, "$."+source, alias)
	if f.DataType != "" {
		expr += fmt.Sprintf(".cast(%q)", f.DataType)
	}
	return expr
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
		if f.Function == "month" {
			expr = fmt.Sprintf("F.date_format(F.col(%q), \"yyyy-MM\")", f.Name)
		} else if f.Function == "day" {
			expr = fmt.Sprintf("F.dayofmonth(F.col(%q))", f.Name)
		} else if f.Function != "" {
			expr = fmt.Sprintf("F.%s(F.col(%q))", f.Function, f.Name)
		}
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
		varName, sink.Format, mode, partitionClause, "s3a://"+sink.Bucket+"/"+sink.Prefix)
}

func generateTransform(b *strings.Builder, varName string, tc *ast.TransformChain) {
	alias := tc.Alias

	for _, step := range tc.Steps {
		switch step.Type {
		case "col":
			source := step.Args[0]
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.col(%q))\n", varName, varName, alias, source)
		case "cast":
			castType := strings.Join(step.Args, "")
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.col(%q).cast(%q))\n", varName, varName, alias, alias, castType)
		case "default":
			val := step.Args[0]
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.coalesce(F.col(%q), %s))\n",
				varName, varName, alias, alias, formatLit(val))
		case "replace":
			old := step.Args[0]
			new := step.Args[1]
			escaped := strings.ReplaceAll(old, ".", "\\.")
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.regexp_replace(F.col(%q), %q, %q))\n",
				varName, varName, alias, alias, escaped, new)
		case "prefix":
			str := step.Args[0]
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.concat(F.lit(%q), F.col(%q)))\n",
				varName, varName, alias, str, alias)
		case "hash":
			fmt.Fprintf(b, "%s = %s.withColumn(%q, F.sha2(F.col(%q), 256))\n",
				varName, varName, alias, alias)
		}
	}
}

func formatLit(val string) string {
	if isNumeric(val) {
		return fmt.Sprintf("F.lit(%s)", val)
	}
	return fmt.Sprintf("F.lit(%q)", val)
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if (c >= '0' && c <= '9') || c == '.' || c == '-' {
			continue
		}
		return false
	}
	return true
}