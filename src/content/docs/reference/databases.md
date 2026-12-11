---
title: Databases that dbmeta supports, and how much each answers
description: The 49 database products that dbmeta has a model for, with the number of the 80 kinds of object that each answers, and the five tiers of version support.
sidebar:
  order: 2
---

dbmeta has a model for each of these products. A model holds the queries and the fixture for one database. The count is how many of the 80 [kinds of object](/reference/object-kinds/) the product answers at its newest release. An older release can answer fewer.

<!-- generate databases -->
| Database | `dbmeta.Dialect` | Kinds answered of 80 |
| --- | --- | ---: |
| PostgreSQL | `dbmeta.PostgreSQL` | 69 |
| MariaDB | `dbmeta.MySQL` | 33 |
| MySQL | `dbmeta.MySQL` | 31 |
| SQLite (embedded) | `dbmeta.SQLite3` | 15 |
| DuckDB (embedded) | `dbmeta.DuckDB` | 23 |
| SQL Server | `dbmeta.SQLServer` | 41 |
| Oracle | `dbmeta.Oracle` | 39 |
| Apache Cassandra | `dbmeta.Cassandra` | 17 |
| ScyllaDB | `dbmeta.Cassandra` | 18 |
| ClickHouse | `dbmeta.ClickHouse` | 26 |
| Trino | `dbmeta.Trino` | 13 |
| Presto | `dbmeta.Presto` | 9 |
| Firebird | `dbmeta.Firebird` | 25 |
| SAP HANA | `dbmeta.HANA` | 33 |
| Apache Hive | `dbmeta.Hive` | 18 |
| Exasol | `dbmeta.Exasol` | 26 |
| Vertica | `dbmeta.Vertica` | 28 |
| Couchbase | `dbmeta.Couchbase` | 12 |
| CockroachDB | `dbmeta.CockroachDB` | 55 |
| CrateDB | `dbmeta.CrateDB` | 27 |
| QuestDB | `dbmeta.QuestDB` | 11 |
| TiDB | `dbmeta.TiDB` | 21 |
| Vitess | `dbmeta.Vitess` | 22 |
| Databend | `dbmeta.Databend` | 20 |
| SingleStore | `dbmeta.MemSQL` | 24 |
| Snowflake | `dbmeta.Snowflake` | 15 |
| Amazon Redshift | `dbmeta.Redshift` | 18 |
| Apache Impala | `dbmeta.Impala` | 11 |
| rqlite | `dbmeta.Rqlite` | 14 |
| InfluxDB 3 | `dbmeta.InfluxDB` | 9 |
| libSQL | `dbmeta.LibSQL` | 15 |
| Neo4j | `dbmeta.Neo4j` | 17 |
| YDB | `dbmeta.YDB` | 7 |
| ArangoDB | `dbmeta.ArangoDB` | 7 |
| InfluxQL | `dbmeta.InfluxQL` | 7 |
| SurrealDB | `dbmeta.SurrealDB` | 18 |
| Apache Avatica | `dbmeta.Avatica` | 24 |
| Apache Druid | `dbmeta.Druid` | 7 |
| Apache Drill | `dbmeta.Drill` | 10 |
| Elasticsearch | `dbmeta.Elasticsearch` | 8 |
| OpenSearch | `dbmeta.OpenSearch` | 3 |
| Apache Solr | `dbmeta.Solr` | 4 |
| Google Spanner | `dbmeta.Spanner` | 22 |
| Google BigQuery | `dbmeta.BigQuery` | 18 |
| Amazon Athena | `dbmeta.Athena` | 8 |
| Databricks | `dbmeta.Databricks` | 17 |
| Azure Cosmos DB | `dbmeta.Cosmos` | 15 |
| Alibaba MaxCompute | `dbmeta.MaxCompute` | 15 |
| Tablestore | `dbmeta.Tablestore` | 4 |
<!-- /generate -->

A native model reads the catalog that the database keeps for itself. That is why PostgreSQL answers 69 kinds and a database with a small catalog answers fewer. The count says what the database has to give. It does not rank the quality of a model.

## Tiers

Never call a version supported without its tier. Each version of a database is in one of five tiers, and the project README defines them:

| Tier | Meaning |
| --- | --- |
| Tested | Tests run on every change, in CI |
| Nightly | Tests run once a night, in CI |
| Verified | Tests run on a development machine before a release, and not in CI |
| Staged | The project can start the server, and no model reads it yet. It is not supported |
| Archived | The queries exist and were checked once, and nothing runs them now |

For example, PostgreSQL releases 9.6, 12, 15 and 19 are Tested, and 10, 11, 13, 14, 16, 17 and 18 are Nightly. SQL Server 2017, 2019, 2022 and 2025 are Tested. SQLite and DuckDB have no server, so the release under test is the one that the Go driver ships.

The [README of dbmeta](https://github.com/xo/dbmeta#version-support) holds the current tiers of each product, and [COVERAGE.md](https://github.com/xo/dbmeta/blob/main/docs/COVERAGE.md) says what each database can and cannot answer, and why.

## A database that is not in the list

If dbmeta has no native model for a database, a shared model that reads `information_schema` answers 12 kinds for any database that has one. It is a smaller answer than a native model gives.
