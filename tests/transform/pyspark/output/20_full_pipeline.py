from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_full_pipeline = spark.read.format("delta").load("s3a://raw/events")
df_full_pipeline = df_full_pipeline.select(
    F.get_json_object(F.col("message"), "$.event_id").alias("event_id"),
    F.get_json_object(F.col("message"), "$.event_id").alias("event_id").cast("string"),
    F.get_json_object(F.col("message"), "$.event_date").alias("event_date"),
    F.get_json_object(F.col("message"), "$.event_date").alias("event_date").cast("date(YYYY-MM-DD)"),
    F.get_json_object(F.col("message"), "$.value").alias("value"),
    F.get_json_object(F.col("message"), "$.value").alias("value").cast("decimal(18,2)")
)
df_full_pipeline = df_full_pipeline.select(
    F.col("event_id").alias("event_date"),
    F.year(F.col("event_date")).cast("date(YYYY)").alias("year"),
    F.date_format(F.col("event_date"), "yyyy-MM").cast("date(YYYY-MM)").alias("month"),
    F.dayofmonth(F.col("event_date")).cast("date(YYYY-MM-DD)").alias("day"),
    F.col("value").alias("value")
)
df_full_pipeline.write.format("delta").mode("overwrite").partitionBy("year","month","day").save("s3a://processed/events_enriched")

