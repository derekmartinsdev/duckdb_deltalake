from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_select_and_explode = spark.read.format("delta").load("s3a://orders/enriched")
df_select_and_explode = df_select_and_explode.withColumn("exploded", F.explode(F.from_json(F.get_json_object(F.col("message"), "$.line_items"), "array<string>"))).select("exploded.*")
df_select_and_explode = df_select_and_explode.select(
    F.get_json_object(F.col("message"), "$.order_id").alias("order_id"),
    F.get_json_object(F.col("message"), "$.order_id").alias("order_id").cast("string"),
    F.get_json_object(F.col("message"), "$.customer_id").alias("customer_id"),
    F.get_json_object(F.col("message"), "$.customer_id").alias("customer_id").cast("string"),
    F.get_json_object(F.col("message"), "$.total").alias("total"),
    F.get_json_object(F.col("message"), "$.total").alias("total").cast("decimal(18,2)"),
    F.get_json_object(F.col("exploded"), "$.product_id").alias("product_id"),
    F.get_json_object(F.col("exploded"), "$.product_id").alias("product_id").cast("string"),
    F.get_json_object(F.col("exploded"), "$.item_price").alias("item_price"),
    F.get_json_object(F.col("exploded"), "$.item_price").alias("item_price").cast("decimal(18,2)"),
    F.get_json_object(F.col("exploded"), "$.item_qty").alias("item_qty"),
    F.get_json_object(F.col("exploded"), "$.item_qty").alias("item_qty").cast("bigint")
)

