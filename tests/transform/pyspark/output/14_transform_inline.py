from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_transform_inline = spark.read.format("delta").load("s3a://data/metrics")
df_transform_inline = df_transform_inline.select(
    F.get_json_object(F.col("message"), "$.raw_score").alias("raw_score"),
    F.get_json_object(F.col("message"), "$.raw_score").alias("raw_score").cast("string")
)
df_transform_inline = df_transform_inline.withColumn("score", F.col("raw_score"))
df_transform_inline = df_transform_inline.withColumn("score", F.col("score").cast("decimal(18,2)"))
df_transform_inline = df_transform_inline.withColumn("score", F.coalesce(F.col("score"), F.lit(0)))
df_transform_inline = df_transform_inline.withColumn("score", F.col("score").cast("bigint"))
df_transform_inline = df_transform_inline.select(
    F.col("score").cast("bigint").alias("score")
)

