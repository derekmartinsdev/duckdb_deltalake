from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_source_with_array = spark.read.format("delta").load("s3a://data/raw")
df_source_with_array = df_source_with_array.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.tags").alias("tags"),
    F.get_json_object(F.col("message"), "$.tags").alias("tags").cast("string")
)

df_extracted = df_source_with_array
df_extracted = df_extracted.withColumn("exploded", F.explode(F.from_json(F.col("tags"), "array<string>"))).select("exploded.*")
df_extracted = df_extracted.select(
    F.get_json_object(F.col("exploded"), "$.tag").alias("tag"),
    F.get_json_object(F.col("exploded"), "$.tag").alias("tag").cast("string")
)

