from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_explode_nested = spark.read.format("delta").load("s3a://logs/api_logs")
df_explode_nested = df_explode_nested.withColumn("exploded", F.explode(F.from_json(F.get_json_object(F.col("message"), "$.records"), "array<string>"))).select("exploded.*")
df_explode_nested = df_explode_nested.select(
    F.get_json_object(F.col("exploded"), "$.request_id").alias("request_id"),
    F.get_json_object(F.col("exploded"), "$.request_id").alias("request_id").cast("string"),
    F.get_json_object(F.col("exploded"), "$.request.path").alias("path"),
    F.get_json_object(F.col("exploded"), "$.path").alias("path").cast("string"),
    F.get_json_object(F.col("exploded"), "$.request.method").alias("method"),
    F.get_json_object(F.col("exploded"), "$.method").alias("method").cast("string"),
    F.get_json_object(F.col("exploded"), "$.response.status").alias("status"),
    F.get_json_object(F.col("exploded"), "$.status").alias("status").cast("bigint"),
    F.get_json_object(F.col("exploded"), "$.response.duration_ms").alias("duration_ms"),
    F.get_json_object(F.col("exploded"), "$.duration").alias("duration").cast("bigint")
)

