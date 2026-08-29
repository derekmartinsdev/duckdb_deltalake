from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_employees = spark.read.format("delta").load("s3a://hr/employees")
df_employees = df_employees.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.name").alias("name"),
    F.get_json_object(F.col("message"), "$.name").alias("name").cast("string"),
    F.get_json_object(F.col("message"), "$.dept_id").alias("dept_id"),
    F.get_json_object(F.col("message"), "$.dept_id").alias("dept_id").cast("bigint")
)

df_departments = spark.read.format("delta").load("s3a://hr/departments")
df_departments = df_departments.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.dept_name").alias("dept_name"),
    F.get_json_object(F.col("message"), "$.dept_name").alias("dept_name").cast("string")
)

df_salaries = spark.read.format("delta").load("s3a://hr/salaries")
df_salaries = df_salaries.select(
    F.get_json_object(F.col("message"), "$.emp_id").alias("emp_id"),
    F.get_json_object(F.col("message"), "$.emp_id").alias("emp_id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.salary").alias("salary"),
    F.get_json_object(F.col("message"), "$.salary").alias("salary").cast("decimal(18,2)")
)

df_emp_dept = df_emp_dept.alias("employees").join(df_departments.alias("departments"), F.col("employees.dept_id") == F.col("departments.id"), "inner")
df_emp_dept = df_emp_dept.select(
    F.col("employees.id").alias("id"),
    F.col("employees.name").alias("name"),
    F.col("departments.dept_name").alias("dept_name")
)

df_emp_dept_sal = df_emp_dept_sal.alias("e").join(df_salaries.alias("s"), F.col("e.id") == F.col("s.emp_id"), "inner")
df_emp_dept_sal = df_emp_dept_sal.select(
    F.col("e.id").alias("id"),
    F.col("e.name").alias("name"),
    F.col("e.dept_name").alias("dept_name"),
    F.col("s.salary").alias("salary")
)

