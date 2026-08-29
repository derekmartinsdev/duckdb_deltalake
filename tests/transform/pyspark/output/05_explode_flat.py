from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_explode_flat = spark.read.format("delta").load("s3a://inventory/items")
df_explode_flat = df_explode_flat.withColumn("exploded", F.explode(F.from_json(F.get_json_object(F.col("message"), "$.items"), "array<string>"))).select("exploded.*")
df_explode_flat = df_explode_flat.select(
    F.get_json_object(F.col("exploded"), "$.sku").alias("sku"),
    F.get_json_object(F.col("exploded"), "$.sku").alias("sku").cast("string"),
    F.get_json_object(F.col("exploded"), "$.qty").alias("qty"),
    F.get_json_object(F.col("exploded"), "$.quantity").alias("quantity").cast("bigint"),
    F.get_json_object(F.col("exploded"), "$.price").alias("price"),
    F.get_json_object(F.col("exploded"), "$.price").alias("price").cast("decimal(18,2)")
)

