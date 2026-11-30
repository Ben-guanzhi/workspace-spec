// Code generated from workspace-spec @ fe3c1831a7548a1617fe32ae2bad1dfd81ab3323. DO NOT EDIT.
//! Language-neutral contract types shared by every Rust host.
#![allow(clippy::derivable_impls)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Capability {
	#[default]
	#[serde(rename = "CAPABILITY_UNSPECIFIED")]
	CapabilityUnspecified = 0,
	#[serde(rename = "CAPABILITY_PACKAGE_READER")]
	CapabilityPackageReader = 1,
	#[serde(rename = "CAPABILITY_JOB_READER")]
	CapabilityJobReader = 2,
	#[serde(rename = "CAPABILITY_SYNONYM_READER")]
	CapabilitySynonymReader = 3,
	#[serde(rename = "CAPABILITY_KEYSET_PAGING")]
	CapabilityKeysetPaging = 4,
	#[serde(rename = "CAPABILITY_SCHEMA_DIFF")]
	CapabilitySchemaDiff = 5,
	#[serde(rename = "CAPABILITY_SQL_FORMAT")]
	CapabilitySqlFormat = 6,
	#[serde(rename = "CAPABILITY_SQL_RISK")]
	CapabilitySqlRisk = 7,
	#[serde(rename = "CAPABILITY_MASKING")]
	CapabilityMasking = 8,
	#[serde(rename = "CAPABILITY_DATA_GEN")]
	CapabilityDataGen = 9,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Code {
	#[default]
	#[serde(rename = "CODE_UNSPECIFIED")]
	CodeUnspecified = 0,
	#[serde(rename = "CODE_NOT_SUPPORTED")]
	CodeNotSupported = 1,
	#[serde(rename = "CODE_INVALID_ARGUMENT")]
	CodeInvalidArgument = 2,
	#[serde(rename = "CODE_CONNECTION")]
	CodeConnection = 3,
	#[serde(rename = "CODE_RISK_REJECTED")]
	CodeRiskRejected = 4,
	#[serde(rename = "CODE_INTERNAL")]
	CodeInternal = 5,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum NodeType {
	#[default]
	#[serde(rename = "NODE_TYPE_UNSPECIFIED")]
	NodeTypeUnspecified = 0,
	#[serde(rename = "NODE_TYPE_DATABASE")]
	NodeTypeDatabase = 1,
	#[serde(rename = "NODE_TYPE_SCHEMA")]
	NodeTypeSchema = 2,
	#[serde(rename = "NODE_TYPE_TABLE")]
	NodeTypeTable = 3,
	#[serde(rename = "NODE_TYPE_VIEW")]
	NodeTypeView = 4,
	#[serde(rename = "NODE_TYPE_COLUMN")]
	NodeTypeColumn = 5,
	#[serde(rename = "NODE_TYPE_INDEX")]
	NodeTypeIndex = 6,
	#[serde(rename = "NODE_TYPE_PROCEDURE")]
	NodeTypeProcedure = 7,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum KeyKind {
	#[default]
	#[serde(rename = "KEY_KIND_NOT_SEEKABLE")]
	KeyKindNotSeekable = 0,
	#[serde(rename = "KEY_KIND_INTEGER")]
	KeyKindInteger = 1,
	#[serde(rename = "KEY_KIND_TEXT")]
	KeyKindText = 2,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Level {
	#[default]
	#[serde(rename = "LEVEL_READ")]
	LevelRead = 0,
	#[serde(rename = "LEVEL_WRITE")]
	LevelWrite = 1,
	#[serde(rename = "LEVEL_DESTRUCTIVE")]
	LevelDestructive = 2,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum DatabaseKind {
	#[default]
	#[serde(rename = "DATABASE_KIND_UNSPECIFIED")]
	DatabaseKindUnspecified = 0,
	#[serde(rename = "DATABASE_KIND_MYSQL")]
	DatabaseKindMysql = 1,
	#[serde(rename = "DATABASE_KIND_POSTGRES")]
	DatabaseKindPostgres = 2,
	#[serde(rename = "DATABASE_KIND_MSSQL")]
	DatabaseKindMssql = 3,
	#[serde(rename = "DATABASE_KIND_ORACLE")]
	DatabaseKindOracle = 4,
	#[serde(rename = "DATABASE_KIND_DM")]
	DatabaseKindDm = 5,
	#[serde(rename = "DATABASE_KIND_MONGO")]
	DatabaseKindMongo = 6,
	#[serde(rename = "DATABASE_KIND_CLICKHOUSE")]
	DatabaseKindClickhouse = 7,
	#[serde(rename = "DATABASE_KIND_DUCKDB")]
	DatabaseKindDuckdb = 8,
	#[serde(rename = "DATABASE_KIND_TRINO")]
	DatabaseKindTrino = 9,
	#[serde(rename = "DATABASE_KIND_REDIS")]
	DatabaseKindRedis = 10,
	#[serde(rename = "DATABASE_KIND_SQLITE")]
	DatabaseKindSqlite = 11,
	#[serde(rename = "DATABASE_KIND_ORACLEDSN")]
	DatabaseKindOracledsn = 12,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ProbeCapabilitiesRequest {
    #[serde(rename = "kind")]
    pub kind: DatabaseKind,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ProbeCapabilitiesResponse {
    #[serde(rename = "kind")]
    pub kind: DatabaseKind,
    #[serde(rename = "supported")]
    pub supported: Vec<Capability>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Error {
    #[serde(rename = "code")]
    pub code: Code,
    #[serde(rename = "message")]
    pub message: String,
    #[serde(rename = "fallbackHint")]
    pub fallback_hint: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CatalogNode {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "type")]
    pub r#type: NodeType,
    #[serde(rename = "qualifiedName")]
    pub qualified_name: String,
    #[serde(rename = "comment")]
    pub comment: String,
    #[serde(rename = "children")]
    pub children: Vec<CatalogNode>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CatalogSnapshot {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "capturedAtUnix")]
    pub captured_at_unix: String,
    #[serde(rename = "roots")]
    pub roots: Vec<CatalogNode>,
    #[serde(rename = "columnKeys")]
    pub column_keys: std::collections::HashMap<String, ColumnKeys>,
    #[serde(rename = "names")]
    pub names: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ColumnKeys {
    #[serde(rename = "names")]
    pub names: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ListSchemasRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ListTablesRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "schema")]
    pub schema: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ListColumnsRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "schema")]
    pub schema: String,
    #[serde(rename = "table")]
    pub table: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct DiffRequest {
    #[serde(rename = "leftSnapshotId")]
    pub left_snapshot_id: String,
    #[serde(rename = "rightSnapshotId")]
    pub right_snapshot_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct DiffResponse {
    #[serde(rename = "statements")]
    pub statements: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Column {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "type")]
    pub r#type: String,
    #[serde(rename = "nullable")]
    pub nullable: bool,
    #[serde(rename = "isPrimaryKey")]
    pub is_primary_key: bool,
    #[serde(rename = "comment")]
    pub comment: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Row {
    #[serde(rename = "values")]
    pub values: Vec<Value>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Value {
    #[serde(rename = "nullValue")]
    pub null_value: String,
    #[serde(rename = "stringValue")]
    pub string_value: String,
    #[serde(rename = "intValue")]
    pub int_value: String,
    #[serde(rename = "uintValue")]
    pub uint_value: String,
    #[serde(rename = "doubleValue")]
    pub double_value: f64,
    #[serde(rename = "boolValue")]
    pub bool_value: bool,
    #[serde(rename = "bytesValue")]
    pub bytes_value: Vec<u8>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueNullValue")]
    pub value_null_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueStringValue")]
    pub value_string_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueIntValue")]
    pub value_int_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueUintValue")]
    pub value_uint_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueDoubleValue")]
    pub value_double_value: Option<f64>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueBoolValue")]
    pub value_bool_value: Option<bool>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "ValueBytesValue")]
    pub value_bytes_value: Option<Vec<u8>>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SeekKey {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "kind")]
    pub kind: KeyKind,
    #[serde(rename = "descending")]
    pub descending: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Page {
    #[serde(rename = "columns")]
    pub columns: Vec<Column>,
    #[serde(rename = "rows")]
    pub rows: Vec<Row>,
    #[serde(rename = "startCursor")]
    pub start_cursor: Vec<String>,
    #[serde(rename = "endCursor")]
    pub end_cursor: Vec<String>,
    #[serde(rename = "hasMore")]
    pub has_more: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct QueryPageRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "sql")]
    pub sql: String,
    #[serde(rename = "limit")]
    pub limit: i32,
    #[serde(rename = "cursor")]
    pub cursor: Vec<String>,
    #[serde(rename = "backward")]
    pub backward: bool,
    #[serde(rename = "keyColumns")]
    pub key_columns: Vec<Column>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolDescriptor {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "description")]
    pub description: String,
    #[serde(rename = "inputSchema")]
    pub input_schema: Vec<u8>,
    #[serde(rename = "outputSchema")]
    pub output_schema: Vec<u8>,
    #[serde(rename = "requiresConfirm")]
    pub requires_confirm: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolCall {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "arguments")]
    pub arguments: Vec<u8>,
    #[serde(rename = "confirmToken")]
    pub confirm_token: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolResult {
    #[serde(rename = "isError")]
    pub is_error: bool,
    #[serde(rename = "content")]
    pub content: Vec<u8>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Risk {
    #[serde(rename = "level")]
    pub level: Level,
    #[serde(rename = "summary")]
    pub summary: String,
    #[serde(rename = "reasons")]
    pub reasons: Vec<String>,
    #[serde(rename = "unboundedScan")]
    pub unbounded_scan: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ConnectionSpec {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "kind")]
    pub kind: DatabaseKind,
    #[serde(rename = "dsn")]
    pub dsn: String,
    #[serde(rename = "displayName")]
    pub display_name: String,
    #[serde(rename = "options")]
    pub options: std::collections::HashMap<String, String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SessionHandle {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "connectionId")]
    pub connection_id: String,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "schema")]
    pub schema: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct OpenSessionRequest {
    #[serde(rename = "connection")]
    pub connection: ConnectionSpec,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "schema")]
    pub schema: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct OpenSessionResponse {
    #[serde(rename = "session")]
    pub session: SessionHandle,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CloseSessionRequest {
    #[serde(rename = "sessionId")]
    pub session_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CloseSessionResponse {
}
