from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_simple_select = spark.read.format("delta").load("s3a://test_bucket/raw_data")
df_simple_select = df_simple_select.select(
    F.get_json_object(F.col("message"), "$.name").alias("name"),
    F.get_json_object(F.col("message"), "$.name").alias("name").cast("string")
)

