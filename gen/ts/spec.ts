// Code generated from workspace-spec @ 2c55cb1af015ebb356f6342db7ab0d3efee98f79. DO NOT EDIT.

export enum Capability {
	CapabilityUnspecified = 0,
	CapabilityPackageReader = 1,
	CapabilityJobReader = 2,
	CapabilitySynonymReader = 3,
	CapabilityKeysetPaging = 4,
	CapabilitySchemaDiff = 5,
	CapabilitySqlFormat = 6,
	CapabilitySqlRisk = 7,
	CapabilityMasking = 8,
	CapabilityDataGen = 9,
}

export enum Code {
	CodeUnspecified = 0,
	CodeNotSupported = 1,
	CodeInvalidArgument = 2,
	CodeConnection = 3,
	CodeRiskRejected = 4,
	CodeInternal = 5,
}

export enum NodeType {
	NodeTypeUnspecified = 0,
	NodeTypeDatabase = 1,
	NodeTypeSchema = 2,
	NodeTypeTable = 3,
	NodeTypeView = 4,
	NodeTypeColumn = 5,
	NodeTypeIndex = 6,
	NodeTypeProcedure = 7,
}

export enum KeyKind {
	KeyKindNotSeekable = 0,
	KeyKindInteger = 1,
	KeyKindText = 2,
}

export enum Level {
	LevelRead = 0,
	LevelWrite = 1,
	LevelDestructive = 2,
}

export enum DatabaseKind {
	DatabaseKindUnspecified = 0,
	DatabaseKindMysql = 1,
	DatabaseKindPostgres = 2,
	DatabaseKindMssql = 3,
	DatabaseKindOracle = 4,
	DatabaseKindDm = 5,
	DatabaseKindMongo = 6,
	DatabaseKindClickhouse = 7,
	DatabaseKindDuckdb = 8,
	DatabaseKindTrino = 9,
	DatabaseKindRedis = 10,
	DatabaseKindSqlite = 11,
	DatabaseKindOracledsn = 12,
}

export interface ProbeCapabilitiesRequest {
	kind?: DatabaseKind;
}

export interface ProbeCapabilitiesResponse {
	kind?: DatabaseKind;
	supported: Array<Capability>;
}

export interface Error {
	code?: Code;
	message?: string;
	fallback_hint?: string;
}

export interface CatalogNode {
	name?: string;
	type?: NodeType;
	qualified_name?: string;
	comment?: string;
	children: Array<CatalogNode>;
}

export interface CatalogSnapshot {
	id?: string;
	captured_at_unix?: string;
	roots: Array<CatalogNode>;
	column_keys: Record<string, ColumnKeys>;
	names: Array<string>;
}

export interface ColumnKeys {
	names: Array<string>;
}

export interface ListSchemasRequest {
	session_id?: string;
}

export interface ListTablesRequest {
	session_id?: string;
	database?: string;
	schema?: string;
}

export interface ListColumnsRequest {
	session_id?: string;
	database?: string;
	schema?: string;
	table?: string;
}

export interface DiffRequest {
	left_snapshot_id?: string;
	right_snapshot_id?: string;
}

export interface DiffResponse {
	statements: Array<string>;
}

export interface Column {
	name?: string;
	type?: string;
	nullable?: boolean;
	is_primary_key?: boolean;
	comment?: string;
}

export interface Row {
	values: Array<Value>;
}

export interface Value {
	null_value?: string;
	string_value?: string;
	int_value?: string;
	uint_value?: string;
	double_value?: number;
	bool_value?: boolean;
	bytes_value?: Uint8Array;
	Value_null_value?: string;
	Value_string_value?: string;
	Value_int_value?: string;
	Value_uint_value?: string;
	Value_double_value?: number;
	Value_bool_value?: boolean;
	Value_bytes_value?: Uint8Array;
}

export interface SeekKey {
	name?: string;
	kind?: KeyKind;
	descending?: boolean;
}

export interface Page {
	columns: Array<Column>;
	rows: Array<Row>;
	start_cursor: Array<string>;
	end_cursor: Array<string>;
	has_more?: boolean;
}

export interface QueryPageRequest {
	session_id?: string;
	database?: string;
	sql?: string;
	limit?: number;
	cursor: Array<string>;
	backward?: boolean;
	key_columns: Array<Column>;
}

export interface ToolDescriptor {
	name?: string;
	description?: string;
	input_schema?: Uint8Array;
	output_schema?: Uint8Array;
	requires_confirm?: boolean;
}

export interface ToolCall {
	name?: string;
	arguments?: Uint8Array;
	confirm_token?: string;
}

export interface ToolResult {
	is_error?: boolean;
	content?: Uint8Array;
}

export interface Risk {
	level?: Level;
	summary?: string;
	reasons: Array<string>;
	unboundedScan?: boolean;
}

export interface ConnectionSpec {
	id?: string;
	kind?: DatabaseKind;
	dsn?: string;
	display_name?: string;
	options: Record<string, string>;
}

export interface SessionHandle {
	id?: string;
	connection_id?: string;
	database?: string;
	schema?: string;
}

export interface OpenSessionRequest {
	connection?: ConnectionSpec;
	database?: string;
	schema?: string;
}

export interface OpenSessionResponse {
	session?: SessionHandle;
}

export interface CloseSessionRequest {
	session_id?: string;
}

export interface CloseSessionResponse {
}
