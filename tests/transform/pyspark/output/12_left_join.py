from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_left_table = spark.read.format("delta").load("s3a://db/customers")
df_left_table = df_left_table.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.name").alias("name"),
    F.get_json_object(F.col("message"), "$.name").alias("name").cast("string")
)

df_right_table = spark.read.format("delta").load("s3a://db/orders")
df_right_table = df_right_table.select(
    F.get_json_object(F.col("message"), "$.customer_id").alias("customer_id"),
    F.get_json_object(F.col("message"), "$.customer_id").alias("customer_id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.total").alias("total"),
    F.get_json_object(F.col("message"), "$.total").alias("total").cast("decimal(18,2)")
)

df_left_joined = df_left_joined.alias("c").join(df_right_table.alias("o"), F.col("c.id") == F.col("o.customer_id"), "left")
df_left_joined = df_left_joined.select(
    F.col("c.id").alias("customer_id"),
    F.col("c.name").alias("name"),
    F.col("o.total").alias("total")
)

