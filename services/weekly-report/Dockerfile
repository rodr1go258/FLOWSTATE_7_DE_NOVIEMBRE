FROM --platform=linux/amd64 apache/hadoop:3.3.6 AS hadoop
FROM eclipse-temurin:17-jre-jammy
RUN apt-get update && apt-get install -y --no-install-recommends postgresql-client python3 && rm -rf /var/lib/apt/lists/*
COPY --from=hadoop /opt/hadoop/share/hadoop/client/hadoop-client-api-*.jar /opt/hadoop/share/hadoop/client/hadoop-client-runtime-*.jar /opt/hadoop/share/hadoop/tools/lib/hadoop-streaming-*.jar /opt/hadoop/share/hadoop/common/lib/commons-cli-*.jar /opt/hadoop/share/hadoop/common/lib/slf4j-api-*.jar /opt/hadoop/share/hadoop/common/lib/commons-logging-*.jar /opt/report-jars/
ENV REPORT_JARS=/opt/report-jars
WORKDIR /opt/weekly-report
COPY . .
RUN sed -i 's/\r$//' *.sh *.py
USER 65534:65534
ENTRYPOINT ["bash","run.sh"]
