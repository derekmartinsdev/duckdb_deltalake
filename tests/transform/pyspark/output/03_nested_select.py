from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_nested_select = spark.read.format("delta").load("s3a://orders/raw")
df_nested_select = df_nested_select.select(
    F.get_json_object(F.col("message"), "$.customer.name").alias("name"),
    F.get_json_object(F.col("message"), "$.customer_name").alias("customer_name").cast("string"),
    F.get_json_object(F.col("message"), "$.customer.address.city").alias("city"),
    F.get_json_object(F.col("message"), "$.city").alias("city").cast("string"),
    F.get_json_object(F.col("message"), "$.customer.address.zipcode").alias("zipcode"),
    F.get_json_object(F.col("message"), "$.zip").alias("zip").cast("string"),
    F.get_json_object(F.col("message"), "$.order.total").alias("total"),
    F.get_json_object(F.col("message"), "$.total").alias("total").cast("decimal(18,2)"),
    F.get_json_object(F.col("message"), "$.order.status").alias("status"),
    F.get_json_object(F.col("message"), "$.status").alias("status").cast("string")
)

