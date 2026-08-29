from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_select_alias_only = spark.read.format("delta").load("s3a://data/records")
df_select_alias_only = df_select_alias_only.select(
    F.get_json_object(F.col("message"), "$.first_name").alias("first_name"),
    F.get_json_object(F.col("message"), "$.last_name").alias("last_name"),
    F.get_json_object(F.col("message"), "$.birth_date").alias("birth_date")
)
df_select_alias_only = df_select_alias_only.select(
    F.col("first_name").alias("last_name"),
    F.col("birth_date").alias("birth_date")
)

