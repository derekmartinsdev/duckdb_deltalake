from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_type_casting = spark.read.format("delta").load("s3a://finance/transactions")
df_type_casting = df_type_casting.select(
    F.get_json_object(F.col("message"), "$.id").alias("id"),
    F.get_json_object(F.col("message"), "$.id").alias("id").cast("bigint"),
    F.get_json_object(F.col("message"), "$.amount").alias("amount"),
    F.get_json_object(F.col("message"), "$.amount").alias("amount").cast("decimal(18,4)"),
    F.get_json_object(F.col("message"), "$.rate").alias("rate"),
    F.get_json_object(F.col("message"), "$.rate").alias("rate").cast("decimal(10,6)"),
    F.get_json_object(F.col("message"), "$.settled_date").alias("settled_date"),
    F.get_json_object(F.col("message"), "$.settled_date").alias("settled_date").cast("date(YYYY-MM-DD)"),
    F.get_json_object(F.col("message"), "$.description").alias("description"),
    F.get_json_object(F.col("message"), "$.description").alias("description").cast("string"),
    F.get_json_object(F.col("message"), "$.active").alias("active"),
    F.get_json_object(F.col("message"), "$.active").alias("active").cast("bigint")
)

