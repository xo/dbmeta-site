---
title: The 80 kinds of object that dbmeta reads
description: Every kind of database object that dbmeta can read, such as tables, columns, indexes, sequences and privileges, with its Go value and the number of databases that answer it.
sidebar:
  order: 1
---

dbmeta asks every database the same 80 questions. Each question is one kind of object. A database answers the kinds that it has. PostgreSQL answers the most, because PostgreSQL is the model.

The table is made from dbmeta itself, so it is always for the release that this site pins. For the fields and parameters of each kind, read [the catalog](/reference/api-catalog/) or the [Go reference](https://pkg.go.dev/github.com/xo/dbmeta).

<!-- generate kinds -->
| Kind | Value | Databases that answer it |
| --- | --- | ---: |
| tables | `dbmeta.Tables` | 49 |
| schemas | `dbmeta.Schemas` | 45 |
| columns | `dbmeta.Columns` | 45 |
| indexes | `dbmeta.Indexes` | 30 |
| databases | `dbmeta.Databases` | 39 |
| tablespaces | `dbmeta.Tablespaces` | 7 |
| access methods | `dbmeta.AccessMethods` | 11 |
| languages | `dbmeta.Languages` | 4 |
| conversions | `dbmeta.Conversions` | 2 |
| casts | `dbmeta.Casts` | 2 |
| collations | `dbmeta.Collations` | 18 |
| large objects | `dbmeta.LargeObjects` | 2 |
| event triggers | `dbmeta.EventTriggers` | 5 |
| settings | `dbmeta.Settings` | 33 |
| functions | `dbmeta.Functions` | 40 |
| aggregates | `dbmeta.Aggregates` | 21 |
| types | `dbmeta.Types` | 17 |
| domains | `dbmeta.Domains` | 6 |
| operators | `dbmeta.Operators` | 3 |
| roles | `dbmeta.Roles` | 28 |
| role settings | `dbmeta.RoleSettings` | 5 |
| role grants | `dbmeta.RoleGrants` | 27 |
| privileges | `dbmeta.Privileges` | 32 |
| default acls | `dbmeta.DefaultACLs` | 3 |
| foreign data wrappers | `dbmeta.ForeignDataWrappers` | 4 |
| foreign servers | `dbmeta.ForeignServers` | 12 |
| user mappings | `dbmeta.UserMappings` | 8 |
| foreign tables | `dbmeta.ForeignTables` | 11 |
| foreign options | `dbmeta.ForeignOptions` | 1 |
| column privileges | `dbmeta.ColumnPrivileges` | 4 |
| publications | `dbmeta.Publications` | 5 |
| publication tables | `dbmeta.PublicationTables` | 5 |
| subscriptions | `dbmeta.Subscriptions` | 4 |
| subscription connections | `dbmeta.SubscriptionConnections` | 1 |
| text search parsers | `dbmeta.TextSearchParsers` | 2 |
| text search parser functions | `dbmeta.TextSearchParserFunctions` | 1 |
| text search parser token types | `dbmeta.TextSearchParserTokenTypes` | 1 |
| text search dictionaries | `dbmeta.TextSearchDictionaries` | 2 |
| text search templates | `dbmeta.TextSearchTemplates` | 2 |
| text search configs | `dbmeta.TextSearchConfigs` | 3 |
| text search config maps | `dbmeta.TextSearchConfigMaps` | 1 |
| operator classes | `dbmeta.OperatorClasses` | 2 |
| operator families | `dbmeta.OperatorFamilies` | 2 |
| operator family operators | `dbmeta.OperatorFamilyOperators` | 2 |
| operator family functions | `dbmeta.OperatorFamilyFunctions` | 2 |
| extensions | `dbmeta.Extensions` | 6 |
| extension objects | `dbmeta.ExtensionObjects` | 2 |
| extended stats | `dbmeta.ExtendedStats` | 6 |
| comments | `dbmeta.Comments` | 27 |
| index columns | `dbmeta.IndexColumns` | 30 |
| constraints | `dbmeta.Constraints` | 33 |
| triggers | `dbmeta.Triggers` | 18 |
| sequences | `dbmeta.Sequences` | 17 |
| partitioned tables | `dbmeta.PartitionedTables` | 20 |
| partitions | `dbmeta.Partitions` | 15 |
| inherits | `dbmeta.Inherits` | 1 |
| policies | `dbmeta.Policies` | 6 |
| rules | `dbmeta.Rules` | 1 |
| not nulls | `dbmeta.NotNulls` | 7 |
| constraint columns | `dbmeta.ConstraintColumns` | 31 |
| routine parameters | `dbmeta.RoutineParameters` | 19 |
| enum values | `dbmeta.EnumValues` | 3 |
| views | `dbmeta.Views` | 38 |
| view dependencies | `dbmeta.ViewDependencies` | 4 |
| source | `dbmeta.Source` | 1 |
| synonyms | `dbmeta.Synonyms` | 2 |
| materialized views | `dbmeta.MaterializedViews` | 1 |
| events | `dbmeta.Events` | 2 |
| materialized view logs | `dbmeta.MaterializedViewLogs` | 1 |
| xml schema collections | `dbmeta.XMLSchemaCollections` | 1 |
| subpartition templates | `dbmeta.SubpartitionTemplates` | 1 |
| subpartitions | `dbmeta.Subpartitions` | 1 |
| grants | `dbmeta.Grants` | 5 |
| partition functions | `dbmeta.PartitionFunctions` | 1 |
| partition schemes | `dbmeta.PartitionSchemes` | 1 |
| type attributes | `dbmeta.TypeAttributes` | 1 |
| column stats | `dbmeta.ColumnStats` | 11 |
| current schema | `dbmeta.CurrentSchema` | 39 |
| current user | `dbmeta.CurrentUser` | 35 |
| current database | `dbmeta.CurrentDatabase` | 13 |
<!-- /generate -->
