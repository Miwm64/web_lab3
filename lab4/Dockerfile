FROM maven:3.9.13-eclipse-temurin-25 AS build
WORKDIR /app
COPY pom.xml .
COPY src ./src
RUN mvn -B package

FROM quay.io/wildfly/wildfly:latest-jdk25
COPY --from=build /app/target/web-lab4.war /opt/jboss/wildfly/standalone/deployments/lab4.war