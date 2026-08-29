from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_date_functions = spark.read.format("delta").load("s3a://events/logs")
df_date_functions = df_date_functions.select(
    F.get_json_object(F.col("message"), "$.timestamp").alias("timestamp"),
    F.get_json_object(F.col("message"), "$.timestamp").alias("timestamp").cast("date(YYYY-MM-DD)")
)
df_date_functions = df_date_functions.select(
    F.col("timestamp").alias("timestamp")
)

