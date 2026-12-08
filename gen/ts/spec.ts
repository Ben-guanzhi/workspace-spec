// Code generated from workspace-spec @ 5b8373c97e86ec5a7e86e1feae63a7f32bb06abd. DO NOT EDIT.

export enum AdviceKind {
	AdviceKindUnspecified = 0,
	AdviceKindQuery = 1,
	AdviceKindMask = 2,
	AdviceKindIndex = 3,
}

export enum AdviceIntent {
	AdviceIntentUnspecified = 0,
	AdviceIntentSuggest = 1,
}

export enum ExecutionMode {
	AdviceExecutionSuggest = 0,
	AdviceExecutionConfirm = 1,
}

export enum SignatureAlgorithm {
	SignatureAlgorithmUnspecified = 0,
	SignatureAlgorithmCosignEcdsaP256 = 1,
	SignatureAlgorithmCosignRsaPss = 2,
	SignatureAlgorithmInTotoDsse = 3,
	SignatureAlgorithmEd25519 = 4,
}

export enum VerificationStatus {
	VerificationStatusUnspecified = 0,
	VerificationStatusVerified = 1,
	VerificationStatusUnsigned = 2,
	VerificationStatusInvalid = 3,
	VerificationStatusUnverified = 4,
}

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

export enum TablePriority {
	TablePriorityUnspecified = 0,
	TablePriorityCore = 1,
	TablePriorityNormal = 2,
	TablePriorityAuxiliary = 3,
}

export enum TruncationReason {
	TruncationReasonUnspecified = 0,
	TruncationReasonTables = 1,
	TruncationReasonColumns = 2,
	TruncationReasonComments = 3,
	TruncationReasonForeignKeys = 4,
}

export enum RetirementPhase {
	RetirementPhaseUnspecified = 0,
	RetirementPhaseActive = 1,
	RetirementPhaseDeprecated = 2,
	RetirementPhaseSunset = 3,
	RetirementPhaseRetired = 4,
}

export enum LicenseKind {
	LicenseKindUnspecified = 0,
	LicenseKindPerSeat = 1,
	LicenseKindSite = 2,
	LicenseKindOem = 3,
	LicenseKindTrial = 4,
}

export enum LicenseCheckStage {
	LicenseCheckStageUnspecified = 0,
	LicenseCheckStageInstall = 1,
	LicenseCheckStageRuntime = 2,
	LicenseCheckStageGrace = 3,
}

export enum SettlementStatus {
	SettlementStatusUnspecified = 0,
	SettlementStatusPending = 1,
	SettlementStatusSettled = 2,
	SettlementStatusDisputed = 3,
}

export enum Currency {
	CurrencyUnspecified = 0,
	CurrencyCny = 1,
	CurrencyUsd = 2,
	CurrencyEur = 3,
	CurrencyJpy = 4,
	CurrencyGbp = 5,
}

export enum DeliveryMode {
	DeliveryModeUnspecified = 0,
	DeliveryModeElectronic = 1,
	DeliveryModePaper = 2,
	DeliveryModeNone = 3,
}

export enum EmbeddedTarget {
	EmbeddedTargetUnspecified = 0,
	EmbeddedTargetInTree = 1,
	EmbeddedTargetSidecar = 2,
	EmbeddedTargetCgo = 3,
	EmbeddedTargetWasm = 4,
}

export enum EmbeddedAbiError {
	EmbeddedErrUnspecified = 0,
	EmbeddedErrAbiMismatch = 1,
	EmbeddedErrUnknownSymbol = 2,
	EmbeddedErrTooLarge = 3,
	EmbeddedErrCapabilityNotPure = 4,
	EmbeddedErrInternal = 5,
}

export enum ExtensionKind {
	ExtensionKindUnspecified = 0,
	ExtensionKindExtension = 1,
	ExtensionKindPlugin = 2,
	ExtensionKindTool = 3,
}

export enum ExtensionRuntime {
	ExtensionRuntimeUnspecified = 0,
	ExtensionRuntimeInproc = 1,
	ExtensionRuntimeWasm = 2,
	ExtensionRuntimeProcess = 3,
}

export enum ExtensionProtocol {
	ExtensionProtocolUnspecified = 0,
	ExtensionProtocolPluginV2 = 1,
	ExtensionProtocolPluginV3 = 2,
	ExtensionProtocolMcp = 3,
	ExtensionProtocolLsp = 4,
	ExtensionProtocolHttpJson = 5,
}

export enum EntrypointType {
	EntrypointTypeUnspecified = 0,
	EntrypointTypeDialectProvider = 1,
	EntrypointTypeCatalogObjectProvider = 2,
	EntrypointTypeConnectionOpener = 3,
	EntrypointTypeGridRenderer = 4,
	EntrypointTypeCellEditor = 5,
	EntrypointTypeResultTransformer = 6,
	EntrypointTypeImporter = 7,
	EntrypointTypeExporter = 8,
	EntrypointTypeSqlAction = 9,
	EntrypointTypeEditorIntelligence = 10,
	EntrypointTypeAiToolProvider = 11,
	EntrypointTypeUiSkin = 12,
	EntrypointTypePolicyEnforcer = 13,
	EntrypointTypeLogSink = 14,
}

export enum Permission {
	PermissionUnspecified = 0,
	PermissionNetDb = 1,
	PermissionNetMcp = 2,
	PermissionNetGeneral = 3,
	PermissionFsReadConfig = 4,
	PermissionFsWriteData = 5,
	PermissionProcessSpawn = 6,
	PermissionEnvRead = 7,
	PermissionUiClipboard = 8,
	PermissionUiNotify = 9,
}

export enum DataPolicy {
	DataPolicyUnspecified = 0,
	DataPolicyExportThenPreserve = 1,
	DataPolicyExportThenDelete = 2,
	DataPolicyNoUserData = 3,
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

export enum SensitivityLevel {
	SensitivityLevelUnspecified = 0,
	SensitivityLevelPublic = 1,
	SensitivityLevelInternal = 2,
	SensitivityLevelConfidential = 3,
	SensitivityLevelRestricted = 4,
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

export interface AdviceEvidence {
	source?: string;
	field?: string;
	detail?: string;
}

export interface Advice {
	adviceId?: string;
	kind?: AdviceKind;
	intent?: AdviceIntent;
	summary?: string;
	rationale?: string;
	confidence?: number;
	evidence: Array<AdviceEvidence>;
	expiresAt?: string;
	maskingPolicyId?: string;
	suggestedSql?: string;
	executionMode?: ExecutionMode;
}

export interface AdviceRequest {
	sessionId?: string;
	kinds: Array<AdviceKind>;
	sql?: string;
	profileId?: string;
	executionMode?: ExecutionMode;
	maxResults?: number;
}

export interface AdviceResponse {
	advices: Array<Advice>;
	executable?: boolean;
	note?: string;
}

export interface AdviceSafetyCheck {
	checkId?: string;
	executable?: boolean;
	allSuggest?: boolean;
	compliant?: boolean;
}

export interface ConfirmCredential {
	credentialId?: string;
	issuedAt?: string;
	expireAt?: string;
	source?: string;
}

export interface AdviceAudit {
	adviceId?: string;
	executedAt?: string;
	executor?: string;
	executed?: boolean;
	result?: string;
	wasConfirm?: boolean;
}

export interface AdviceExecutionCheck {
	checkId?: string;
	executable?: boolean;
	allSuggest?: boolean;
	noBatchAuthorized?: boolean;
	credentialOnlyWhenConfirmed?: boolean;
	compliant?: boolean;
}

export interface SignatureEnvelope {
	payloadType?: string;
	payload?: string;
	signature?: string;
	keyId?: string;
	algorithm?: SignatureAlgorithm;
	artifactDigest?: string;
}

export interface SBOMReference {
	format?: string;
	uri?: string;
	digest?: string;
}

export interface ProvenanceAssertion {
	builderId?: string;
	sourceRepository?: string;
	sourceRef?: string;
	buildInvocation?: string;
	materialDigests: Array<string>;
}

export interface AttestationBundle {
	artifactName?: string;
	artifactVersion?: string;
	signature?: SignatureEnvelope;
	sbom?: SBOMReference;
	provenance?: ProvenanceAssertion;
	directoryDigest?: string;
	status?: VerificationStatus;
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
	fallbackHint?: string;
}

export interface CatalogNode {
	name?: string;
	type?: NodeType;
	qualifiedName?: string;
	comment?: string;
	children: Array<CatalogNode>;
}

export interface CatalogSnapshot {
	id?: string;
	capturedAtUnix?: string;
	roots: Array<CatalogNode>;
	columnKeys: Record<string, ColumnKeys>;
	names: Array<string>;
}

export interface ColumnKeys {
	names: Array<string>;
}

export interface ListSchemasRequest {
	sessionId?: string;
}

export interface ListTablesRequest {
	sessionId?: string;
	database?: string;
	schema?: string;
}

export interface ListColumnsRequest {
	sessionId?: string;
	database?: string;
	schema?: string;
	table?: string;
}

export interface DiffRequest {
	leftSnapshotId?: string;
	rightSnapshotId?: string;
}

export interface DiffResponse {
	statements: Array<string>;
}

export interface ColumnSummary {
	name?: string;
	typeName?: string;
	nullable?: boolean;
	primaryKey?: boolean;
	comment?: string;
}

export interface ForeignKeySummary {
	name?: string;
	columns: Array<string>;
	refTable?: string;
	refColumns: Array<string>;
}

export interface TableSummary {
	name?: string;
	schema?: string;
	columns: Array<ColumnSummary>;
	foreignKeys: Array<ForeignKeySummary>;
	priority?: TablePriority;
	truncatedColumns?: number;
}

export interface SampleConstraint {
	maxRows?: number;
	maxCellBytes?: number;
}

export interface ContextRequest {
	connectionId?: string;
	schema?: string;
	tables: Array<string>;
	tokenBudget?: number;
	includeComments?: boolean;
	sample?: SampleConstraint;
	priorityOverrides: Record<string, TablePriority>;
}

export interface Truncation {
	reason?: TruncationReason;
	detail?: string;
	affected: Array<string>;
}

export interface ContextPack {
	tables: Array<TableSummary>;
	estimatedTokens?: number;
	truncations: Array<Truncation>;
	schemaFingerprint?: string;
}

export interface BuildContextRequest {
	request?: ContextRequest;
}

export interface BuildContextResponse {
	pack?: ContextPack;
	error?: Error;
}

export interface DeprecationInfo {
	contract?: string;
	phase?: RetirementPhase;
	deprecatedIn?: string;
	sunsetVersion?: string;
	successor?: string;
	reason?: string;
	migration?: string;
	consumers: Array<string>;
}

export interface RetirementReport {
	entries: Array<DeprecationInfo>;
	compliant?: boolean;
	violations: Array<string>;
}

export interface LicenseSpec {
	kind?: LicenseKind;
	spdxExpression?: string;
	commercialSku?: string;
	seatLimit?: string;
	trialEndsAt?: string;
}

export interface LicenseCheckRequest {
	license?: LicenseSpec;
	stage?: LicenseCheckStage;
	deviceHash?: string;
}

export interface LicenseCheckResponse {
	allowed?: boolean;
	reason?: string;
	graceEndsAt?: string;
}

export interface MeteringEvent {
	pluginId?: string;
	version?: string;
	feature?: string;
	count?: string;
	period?: string;
	deviceHash?: string;
}

export interface MeteringBatch {
	events: Array<MeteringEvent>;
	batchId?: string;
	aggregatedAt?: string;
}

export interface SettlementStatementRequest {
	pluginId?: string;
	period?: string;
	cursor?: string;
}

export interface SettlementLine {
	feature?: string;
	units?: string;
	amountMinor?: string;
	currency?: string;
}

export interface SettlementStatement {
	pluginId?: string;
	period?: string;
	lines: Array<SettlementLine>;
	totalMinor?: string;
	currency?: string;
	externalRef?: string;
}

export interface SettlementRequest {
	pluginId?: string;
	period?: string;
	idempotencyKey?: string;
}

export interface SettlementResponse {
	status?: SettlementStatus;
	externalRef?: string;
	settledAt?: string;
}

export interface RegionRoute {
	regionCode?: string;
	settlementEntity?: string;
	deliveryMode?: DeliveryMode;
}

export interface TaxProfile {
	regionCode?: string;
	taxId?: string;
	taxRate?: number;
	taxKind?: string;
}

export interface InvoiceRef {
	invoiceId?: string;
	currency?: Currency;
	issuedAt?: string;
	documentUrl?: string;
}

export interface SettlementRequestV11 {
	base?: SettlementRequest;
	route?: RegionRoute;
	tax?: TaxProfile;
	invoice?: InvoiceRef;
}

export interface RegionComplianceCheck {
	regionCode?: string;
	route?: RegionRoute;
	tax?: TaxProfile;
	consistent?: boolean;
}

export interface SettlementStatementRequestV1 {
	pluginId?: string;
	period?: string;
	cursor?: string;
	sandbox?: boolean;
}

export interface SettlementStatementResponseV1 {
	settlement?: SettlementStatementRequestV1;
	status?: SettlementStatus;
	lines: Array<SettlementLine>;
	totalMinor?: string;
	currency?: string;
	externalRef?: string;
	mismatch?: string;
}

export interface SettlementRequestV1 {
	base?: SettlementRequest;
	route?: RegionRoute;
	tax?: TaxProfile;
	invoice?: InvoiceRef;
	sandbox?: boolean;
	idempotencyKey?: string;
}

export interface SettlementRefundRequest {
	base?: SettlementRequest;
	disputeReason?: string;
	externalRef?: string;
}

export interface SettlementRefundResponse {
	status?: SettlementStatus;
	externalRef?: string;
	settledAt?: string;
	resolvedByExternal?: boolean;
}

export interface ReconcileRequest {
	pluginId?: string;
	period?: string;
	externalRef?: string;
	sandbox?: boolean;
}

export interface ReconcileResponse {
	consistent?: boolean;
	mismatchedFeatures?: string;
	reason?: string;
}

export interface EmbeddedAbiHeader {
	abiVersion?: number;
	minAbiVersion?: number;
	targetTriple?: string;
	capabilityRevision?: string;
}

export interface EmbeddedExport {
	symbol?: string;
	capability?: string;
	signature?: string;
	pure?: boolean;
}

export interface EmbeddedMemoryContract {
	ownership?: string;
	encoding?: string;
	maxRequestBytes?: number;
	maxResponseBytes?: number;
}

export interface EmbeddedAbiDescriptor {
	header?: EmbeddedAbiHeader;
	exports: Array<EmbeddedExport>;
	memory?: EmbeddedMemoryContract;
}

export interface HostConstraint {
	versionRange?: string;
	protocol?: ExtensionProtocol;
}

export interface Entrypoint {
	type?: EntrypointType;
	id?: string;
	impl?: string;
}

export interface ExtensionRequires {
	id?: string;
	version?: string;
	optional?: boolean;
}

export interface UninstallPolicy {
	dataPolicy?: DataPolicy;
	requiresNoActiveConnection?: boolean;
}

export interface ExtensionMetadata {
	id?: string;
	name?: string;
	version?: string;
	vendor?: string;
	license?: string;
	description?: string;
}

export interface ExtensionSpec {
	host?: HostConstraint;
	runtime?: ExtensionRuntime;
	entrypoints: Array<Entrypoint>;
	permissions: Array<Permission>;
	requires: Array<ExtensionRequires>;
	uninstall?: UninstallPolicy;
}

export interface ExtensionManifest {
	apiVersion?: string;
	kind?: ExtensionKind;
	metadata?: ExtensionMetadata;
	spec?: ExtensionSpec;
}

export interface Column {
	name?: string;
	type?: string;
	nullable?: boolean;
	isPrimaryKey?: boolean;
	comment?: string;
}

export interface Row {
	values: Array<Value>;
}

export interface Value {
	nullValue?: string;
	stringValue?: string;
	intValue?: string;
	uintValue?: string;
	doubleValue?: number;
	boolValue?: boolean;
	bytesValue?: Uint8Array;
	ValueNullValue?: string;
	ValueStringValue?: string;
	ValueIntValue?: string;
	ValueUintValue?: string;
	ValueDoubleValue?: number;
	ValueBoolValue?: boolean;
	ValueBytesValue?: Uint8Array;
}

export interface SeekKey {
	name?: string;
	kind?: KeyKind;
	descending?: boolean;
}

export interface Page {
	columns: Array<Column>;
	rows: Array<Row>;
	startCursor: Array<string>;
	endCursor: Array<string>;
	hasMore?: boolean;
}

export interface QueryPageRequest {
	sessionId?: string;
	database?: string;
	sql?: string;
	limit?: number;
	cursor: Array<string>;
	backward?: boolean;
	keyColumns: Array<Column>;
}

export interface ToolDescriptor {
	name?: string;
	description?: string;
	inputSchema?: Uint8Array;
	outputSchema?: Uint8Array;
	requiresConfirm?: boolean;
}

export interface ToolCall {
	name?: string;
	arguments?: Uint8Array;
	confirmToken?: string;
}

export interface ToolResult {
	isError?: boolean;
	content?: Uint8Array;
}

export interface Risk {
	level?: Level;
	summary?: string;
	reasons: Array<string>;
	unboundedScan?: boolean;
}

export interface SemanticColumn {
	schema?: string;
	table?: string;
	column?: string;
	sensitivity?: SensitivityLevel;
	maskingPolicyId?: string;
}

export interface SemanticProfile {
	profileId?: string;
	version?: number;
	columns: Array<SemanticColumn>;
	source?: string;
}

export interface SemanticMaskingCheck {
	profileId?: string;
	maskingPolicyId?: string;
	sensitivity?: SensitivityLevel;
	consistent?: boolean;
}

export interface ConnectionSpec {
	id?: string;
	kind?: DatabaseKind;
	dsn?: string;
	displayName?: string;
	options: Record<string, string>;
}

export interface SessionHandle {
	id?: string;
	connectionId?: string;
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
	sessionId?: string;
}

export interface CloseSessionResponse {
}
