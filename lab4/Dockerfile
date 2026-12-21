FROM maven:3.9.13-eclipse-temurin-25 AS build
WORKDIR /app
COPY pom.xml .
COPY src ./src
RUN mvn -B -ntp package org.apache.maven.plugins:maven-dependency-plugin:3.9.0:copy \
    -Dartifact=org.postgresql:postgresql:42.7.15 -DoutputDirectory=target/driver -Dmdep.stripVersion=true

FROM quay.io/wildfly/wildfly:42.0.1.Final-jdk25
RUN --mount=type=bind,from=build,source=/app/target/driver/postgresql.jar,target=/tmp/postgresql.jar \
    --mount=type=bind,source=docker/configure-wildfly.cli,target=/tmp/configure-wildfly.cli \
    "$JBOSS_HOME/bin/jboss-cli.sh" --file=/tmp/configure-wildfly.cli
COPY --from=build /app/target/web-lab4.war /opt/jboss/wildfly/standalone/deployments/lab4.war
