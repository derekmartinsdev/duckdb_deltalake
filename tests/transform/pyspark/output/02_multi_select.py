from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_multi_select = spark.read.format("delta").load("s3a://analytics/events")
df_multi_select = df_multi_select.select(
    F.get_json_object(F.col("message"), "$.user_id").alias("user_id"),
    F.get_json_object(F.col("message"), "$.user_id").alias("user_id").cast("string"),
    F.get_json_object(F.col("message"), "$.event_type").alias("event_type"),
    F.get_json_object(F.col("message"), "$.event_type").alias("event_type").cast("string"),
    F.get_json_object(F.col("message"), "$.amount").alias("amount"),
    F.get_json_object(F.col("message"), "$.amount").alias("amount").cast("decimal(18,2)"),
    F.get_json_object(F.col("message"), "$.created_at").alias("created_at"),
    F.get_json_object(F.col("message"), "$.created_at").alias("created_at").cast("date(YYYY-MM-DD)"),
    F.get_json_object(F.col("message"), "$.count").alias("count"),
    F.get_json_object(F.col("message"), "$.count").alias("count").cast("bigint")
)

