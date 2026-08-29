from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_source = spark.read.format("delta").load("s3a://raw/base")
df_source = df_source.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("string"),
    F.get_json_object(F.col("message"), "$.value").alias("value"),
    F.get_json_object(F.col("message"), "$.value").alias("value").cast("decimal(18,2)")
)

df_derived = df_source
df_derived = df_derived.select(
    F.col("id").alias("id"),
    F.col("id").alias("id").cast("string"),
    F.col("value").alias("value"),
    F.col("value").alias("value").cast("decimal(18,2)")
)

