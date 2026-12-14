FROM --platform=linux/amd64 apache/hadoop:3.3.6 AS hadoop
FROM postgres:16-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends openjdk-17-jre-headless python3 && rm -rf /var/lib/apt/lists/*
COPY --from=hadoop /opt/hadoop /opt/hadoop
ENV HADOOP_HOME=/opt/hadoop JAVA_HOME=/opt/java
RUN ln -s "$(dirname "$(dirname "$(readlink -f "$(command -v java)")")")" /opt/java
WORKDIR /opt/weekly-report
COPY . .
RUN sed -i 's/\r$//' *.sh *.py
USER postgres
ENTRYPOINT ["bash","run.sh"]
