from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_source_a = spark.read.format("delta").load("s3a://db/table_a")
df_source_a = df_source_a.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.name").alias("name"),
    F.get_json_object(F.col("message"), "$.name").alias("name").cast("string")
)

df_source_b = spark.read.format("delta").load("s3a://db/table_b")
df_source_b = df_source_b.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.description").alias("description"),
    F.get_json_object(F.col("message"), "$.description").alias("description").cast("string")
)

df_joined = df_joined.alias("source_a").join(df_source_b.alias("source_b"), F.col("source_a.id") == F.col("source_b.id"), "inner")
df_joined = df_joined.select(
    F.col("source_a.id").alias("id"),
    F.col("source_a.name").alias("name"),
    F.col("source_b.description").alias("description")
)

