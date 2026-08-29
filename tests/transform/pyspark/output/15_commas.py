from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_commas = spark.read.format("delta").load("s3a://data/users")
df_commas = df_commas.select(
    F.get_json_object(F.col("message"), "$.id").alias("id")
)

