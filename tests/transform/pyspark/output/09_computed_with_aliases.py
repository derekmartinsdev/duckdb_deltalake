from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_computed_with_aliases = spark.read.format("delta").load("s3a://warehouse/shipments")
df_computed_with_aliases = df_computed_with_aliases.withColumn("exploded", F.explode(F.from_json(F.get_json_object(F.col("message"), "$.packages"), "array<string>"))).select("exploded.*")
df_computed_with_aliases = df_computed_with_aliases.select(
    F.get_json_object(F.col("exploded"), "$.weight_kg").alias("weight_kg"),
    F.get_json_object(F.col("exploded"), "$.weight").alias("weight").cast("decimal(18,4)"),
    F.get_json_object(F.col("exploded"), "$.rate_per_kg").alias("rate_per_kg"),
    F.get_json_object(F.col("exploded"), "$.rate").alias("rate").cast("decimal(18,4)"),
    F.get_json_object(F.col("exploded"), "$.shipping_cost").alias("shipping_cost").cast("decimal(18,2)")
)
df_computed_with_aliases = df_computed_with_aliases.withColumn("", (F.col("weight") * F.col("rate")))

