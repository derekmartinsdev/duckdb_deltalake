from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_computed_multiply = spark.read.format("delta").load("s3a://sales/line_items")
df_computed_multiply = df_computed_multiply.withColumn("exploded", F.explode(F.from_json(F.get_json_object(F.col("message"), "$.items"), "array<string>"))).select("exploded.*")
df_computed_multiply = df_computed_multiply.select(
    F.get_json_object(F.col("exploded"), "$.unit_price").alias("unit_price"),
    F.get_json_object(F.col("exploded"), "$.unit_price").alias("unit_price").cast("decimal(18,2)"),
    F.get_json_object(F.col("exploded"), "$.quantity").alias("quantity"),
    F.get_json_object(F.col("exploded"), "$.quantity").alias("quantity").cast("bigint"),
    F.get_json_object(F.col("exploded"), "$.total").alias("total").cast("decimal(18,2)"),
    F.get_json_object(F.col("exploded"), "$.discount").alias("discount"),
    F.get_json_object(F.col("exploded"), "$.discount").alias("discount").cast("decimal(5,2)")
)
df_computed_multiply = df_computed_multiply.withColumn("", (F.col("quantity") * F.col("unit_price")))

