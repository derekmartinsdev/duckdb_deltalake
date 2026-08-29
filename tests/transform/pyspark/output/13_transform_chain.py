from pyspark.sql import SparkSession
import pyspark.sql.functions as F


spark = SparkSession.builder.appName("job").getOrCreate()

df_transform_chain = spark.read.format("delta").load("s3a://finance/payments")
df_transform_chain = df_transform_chain.select(
    F.get_json_object(F.col("message"), "$.raw_amount").alias("raw_amount"),
    F.get_json_object(F.col("message"), "$.raw_amount").alias("raw_amount").cast("string")
)
# ⚠️ 7 withColumn calls detected. Consider merging into a single select().
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.col("raw_amount"))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.col("clean_amount").cast("decimal(18,2)"))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.coalesce(F.col("clean_amount"), F.lit(0)))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.col("clean_amount").cast("string"))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.regexp_replace(F.col("clean_amount"), "\\.", ","))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.concat(F.lit("R$"), F.col("clean_amount")))
df_transform_chain = df_transform_chain.withColumn("clean_amount", F.sha2(F.col("clean_amount"), 256))
df_transform_chain = df_transform_chain.select(
    F.col("clean_amount").cast("string").alias("clean_amount")
)

