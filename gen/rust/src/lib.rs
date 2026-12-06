// Code generated from workspace-spec @ 7819e39f976d7e49d604e64a5fb1f39ee5a1fecd. DO NOT EDIT.
//! Language-neutral contract types shared by every Rust host.
#![allow(clippy::derivable_impls)]
use serde::{Deserialize, Serialize};

mod mcp_tools;
pub use mcp_tools::mcp_tools;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum AdviceKind {
	#[default]
	#[serde(rename = "ADVICE_KIND_UNSPECIFIED")]
	AdviceKindUnspecified = 0,
	#[serde(rename = "ADVICE_KIND_QUERY")]
	AdviceKindQuery = 1,
	#[serde(rename = "ADVICE_KIND_MASK")]
	AdviceKindMask = 2,
	#[serde(rename = "ADVICE_KIND_INDEX")]
	AdviceKindIndex = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum AdviceIntent {
	#[default]
	#[serde(rename = "ADVICE_INTENT_UNSPECIFIED")]
	AdviceIntentUnspecified = 0,
	#[serde(rename = "ADVICE_INTENT_SUGGEST")]
	AdviceIntentSuggest = 1,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum ExecutionMode {
	#[default]
	#[serde(rename = "ADVICE_EXECUTION_SUGGEST")]
	AdviceExecutionSuggest = 0,
	#[serde(rename = "ADVICE_EXECUTION_CONFIRM")]
	AdviceExecutionConfirm = 1,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum SignatureAlgorithm {
	#[default]
	#[serde(rename = "SIGNATURE_ALGORITHM_UNSPECIFIED")]
	SignatureAlgorithmUnspecified = 0,
	#[serde(rename = "SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256")]
	SignatureAlgorithmCosignEcdsaP256 = 1,
	#[serde(rename = "SIGNATURE_ALGORITHM_COSIGN_RSA_PSS")]
	SignatureAlgorithmCosignRsaPss = 2,
	#[serde(rename = "SIGNATURE_ALGORITHM_IN_TOTO_DSSE")]
	SignatureAlgorithmInTotoDsse = 3,
	#[serde(rename = "SIGNATURE_ALGORITHM_ED25519")]
	SignatureAlgorithmEd25519 = 4,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum VerificationStatus {
	#[default]
	#[serde(rename = "VERIFICATION_STATUS_UNSPECIFIED")]
	VerificationStatusUnspecified = 0,
	#[serde(rename = "VERIFICATION_STATUS_VERIFIED")]
	VerificationStatusVerified = 1,
	#[serde(rename = "VERIFICATION_STATUS_UNSIGNED")]
	VerificationStatusUnsigned = 2,
	#[serde(rename = "VERIFICATION_STATUS_INVALID")]
	VerificationStatusInvalid = 3,
	#[serde(rename = "VERIFICATION_STATUS_UNVERIFIED")]
	VerificationStatusUnverified = 4,
}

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
pub enum TablePriority {
	#[default]
	#[serde(rename = "TABLE_PRIORITY_UNSPECIFIED")]
	TablePriorityUnspecified = 0,
	#[serde(rename = "TABLE_PRIORITY_CORE")]
	TablePriorityCore = 1,
	#[serde(rename = "TABLE_PRIORITY_NORMAL")]
	TablePriorityNormal = 2,
	#[serde(rename = "TABLE_PRIORITY_AUXILIARY")]
	TablePriorityAuxiliary = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum TruncationReason {
	#[default]
	#[serde(rename = "TRUNCATION_REASON_UNSPECIFIED")]
	TruncationReasonUnspecified = 0,
	#[serde(rename = "TRUNCATION_REASON_TABLES")]
	TruncationReasonTables = 1,
	#[serde(rename = "TRUNCATION_REASON_COLUMNS")]
	TruncationReasonColumns = 2,
	#[serde(rename = "TRUNCATION_REASON_COMMENTS")]
	TruncationReasonComments = 3,
	#[serde(rename = "TRUNCATION_REASON_FOREIGN_KEYS")]
	TruncationReasonForeignKeys = 4,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum RetirementPhase {
	#[default]
	#[serde(rename = "RETIREMENT_PHASE_UNSPECIFIED")]
	RetirementPhaseUnspecified = 0,
	#[serde(rename = "RETIREMENT_PHASE_ACTIVE")]
	RetirementPhaseActive = 1,
	#[serde(rename = "RETIREMENT_PHASE_DEPRECATED")]
	RetirementPhaseDeprecated = 2,
	#[serde(rename = "RETIREMENT_PHASE_SUNSET")]
	RetirementPhaseSunset = 3,
	#[serde(rename = "RETIREMENT_PHASE_RETIRED")]
	RetirementPhaseRetired = 4,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum LicenseKind {
	#[default]
	#[serde(rename = "LICENSE_KIND_UNSPECIFIED")]
	LicenseKindUnspecified = 0,
	#[serde(rename = "LICENSE_KIND_PER_SEAT")]
	LicenseKindPerSeat = 1,
	#[serde(rename = "LICENSE_KIND_SITE")]
	LicenseKindSite = 2,
	#[serde(rename = "LICENSE_KIND_OEM")]
	LicenseKindOem = 3,
	#[serde(rename = "LICENSE_KIND_TRIAL")]
	LicenseKindTrial = 4,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum LicenseCheckStage {
	#[default]
	#[serde(rename = "LICENSE_CHECK_STAGE_UNSPECIFIED")]
	LicenseCheckStageUnspecified = 0,
	#[serde(rename = "LICENSE_CHECK_STAGE_INSTALL")]
	LicenseCheckStageInstall = 1,
	#[serde(rename = "LICENSE_CHECK_STAGE_RUNTIME")]
	LicenseCheckStageRuntime = 2,
	#[serde(rename = "LICENSE_CHECK_STAGE_GRACE")]
	LicenseCheckStageGrace = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum SettlementStatus {
	#[default]
	#[serde(rename = "SETTLEMENT_STATUS_UNSPECIFIED")]
	SettlementStatusUnspecified = 0,
	#[serde(rename = "SETTLEMENT_STATUS_PENDING")]
	SettlementStatusPending = 1,
	#[serde(rename = "SETTLEMENT_STATUS_SETTLED")]
	SettlementStatusSettled = 2,
	#[serde(rename = "SETTLEMENT_STATUS_DISPUTED")]
	SettlementStatusDisputed = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Currency {
	#[default]
	#[serde(rename = "CURRENCY_UNSPECIFIED")]
	CurrencyUnspecified = 0,
	#[serde(rename = "CURRENCY_CNY")]
	CurrencyCny = 1,
	#[serde(rename = "CURRENCY_USD")]
	CurrencyUsd = 2,
	#[serde(rename = "CURRENCY_EUR")]
	CurrencyEur = 3,
	#[serde(rename = "CURRENCY_JPY")]
	CurrencyJpy = 4,
	#[serde(rename = "CURRENCY_GBP")]
	CurrencyGbp = 5,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum DeliveryMode {
	#[default]
	#[serde(rename = "DELIVERY_MODE_UNSPECIFIED")]
	DeliveryModeUnspecified = 0,
	#[serde(rename = "DELIVERY_MODE_ELECTRONIC")]
	DeliveryModeElectronic = 1,
	#[serde(rename = "DELIVERY_MODE_PAPER")]
	DeliveryModePaper = 2,
	#[serde(rename = "DELIVERY_MODE_NONE")]
	DeliveryModeNone = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum EmbeddedTarget {
	#[default]
	#[serde(rename = "EMBEDDED_TARGET_UNSPECIFIED")]
	EmbeddedTargetUnspecified = 0,
	#[serde(rename = "EMBEDDED_TARGET_IN_TREE")]
	EmbeddedTargetInTree = 1,
	#[serde(rename = "EMBEDDED_TARGET_SIDECAR")]
	EmbeddedTargetSidecar = 2,
	#[serde(rename = "EMBEDDED_TARGET_CGO")]
	EmbeddedTargetCgo = 3,
	#[serde(rename = "EMBEDDED_TARGET_WASM")]
	EmbeddedTargetWasm = 4,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum EmbeddedAbiError {
	#[default]
	#[serde(rename = "EMBEDDED_ERR_UNSPECIFIED")]
	EmbeddedErrUnspecified = 0,
	#[serde(rename = "EMBEDDED_ERR_ABI_MISMATCH")]
	EmbeddedErrAbiMismatch = 1,
	#[serde(rename = "EMBEDDED_ERR_UNKNOWN_SYMBOL")]
	EmbeddedErrUnknownSymbol = 2,
	#[serde(rename = "EMBEDDED_ERR_TOO_LARGE")]
	EmbeddedErrTooLarge = 3,
	#[serde(rename = "EMBEDDED_ERR_CAPABILITY_NOT_PURE")]
	EmbeddedErrCapabilityNotPure = 4,
	#[serde(rename = "EMBEDDED_ERR_INTERNAL")]
	EmbeddedErrInternal = 5,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum ExtensionKind {
	#[default]
	#[serde(rename = "EXTENSION_KIND_UNSPECIFIED")]
	ExtensionKindUnspecified = 0,
	#[serde(rename = "EXTENSION_KIND_EXTENSION")]
	ExtensionKindExtension = 1,
	#[serde(rename = "EXTENSION_KIND_PLUGIN")]
	ExtensionKindPlugin = 2,
	#[serde(rename = "EXTENSION_KIND_TOOL")]
	ExtensionKindTool = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum ExtensionRuntime {
	#[default]
	#[serde(rename = "EXTENSION_RUNTIME_UNSPECIFIED")]
	ExtensionRuntimeUnspecified = 0,
	#[serde(rename = "EXTENSION_RUNTIME_INPROC")]
	ExtensionRuntimeInproc = 1,
	#[serde(rename = "EXTENSION_RUNTIME_WASM")]
	ExtensionRuntimeWasm = 2,
	#[serde(rename = "EXTENSION_RUNTIME_PROCESS")]
	ExtensionRuntimeProcess = 3,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum ExtensionProtocol {
	#[default]
	#[serde(rename = "EXTENSION_PROTOCOL_UNSPECIFIED")]
	ExtensionProtocolUnspecified = 0,
	#[serde(rename = "EXTENSION_PROTOCOL_PLUGIN_V2")]
	ExtensionProtocolPluginV2 = 1,
	#[serde(rename = "EXTENSION_PROTOCOL_PLUGIN_V3")]
	ExtensionProtocolPluginV3 = 2,
	#[serde(rename = "EXTENSION_PROTOCOL_MCP")]
	ExtensionProtocolMcp = 3,
	#[serde(rename = "EXTENSION_PROTOCOL_LSP")]
	ExtensionProtocolLsp = 4,
	#[serde(rename = "EXTENSION_PROTOCOL_HTTP_JSON")]
	ExtensionProtocolHttpJson = 5,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum EntrypointType {
	#[default]
	#[serde(rename = "ENTRYPOINT_TYPE_UNSPECIFIED")]
	EntrypointTypeUnspecified = 0,
	#[serde(rename = "ENTRYPOINT_TYPE_DIALECT_PROVIDER")]
	EntrypointTypeDialectProvider = 1,
	#[serde(rename = "ENTRYPOINT_TYPE_CATALOG_OBJECT_PROVIDER")]
	EntrypointTypeCatalogObjectProvider = 2,
	#[serde(rename = "ENTRYPOINT_TYPE_CONNECTION_OPENER")]
	EntrypointTypeConnectionOpener = 3,
	#[serde(rename = "ENTRYPOINT_TYPE_GRID_RENDERER")]
	EntrypointTypeGridRenderer = 4,
	#[serde(rename = "ENTRYPOINT_TYPE_CELL_EDITOR")]
	EntrypointTypeCellEditor = 5,
	#[serde(rename = "ENTRYPOINT_TYPE_RESULT_TRANSFORMER")]
	EntrypointTypeResultTransformer = 6,
	#[serde(rename = "ENTRYPOINT_TYPE_IMPORTER")]
	EntrypointTypeImporter = 7,
	#[serde(rename = "ENTRYPOINT_TYPE_EXPORTER")]
	EntrypointTypeExporter = 8,
	#[serde(rename = "ENTRYPOINT_TYPE_SQL_ACTION")]
	EntrypointTypeSqlAction = 9,
	#[serde(rename = "ENTRYPOINT_TYPE_EDITOR_INTELLIGENCE")]
	EntrypointTypeEditorIntelligence = 10,
	#[serde(rename = "ENTRYPOINT_TYPE_AI_TOOL_PROVIDER")]
	EntrypointTypeAiToolProvider = 11,
	#[serde(rename = "ENTRYPOINT_TYPE_UI_SKIN")]
	EntrypointTypeUiSkin = 12,
	#[serde(rename = "ENTRYPOINT_TYPE_POLICY_ENFORCER")]
	EntrypointTypePolicyEnforcer = 13,
	#[serde(rename = "ENTRYPOINT_TYPE_LOG_SINK")]
	EntrypointTypeLogSink = 14,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Permission {
	#[default]
	#[serde(rename = "PERMISSION_UNSPECIFIED")]
	PermissionUnspecified = 0,
	#[serde(rename = "PERMISSION_NET_DB")]
	PermissionNetDb = 1,
	#[serde(rename = "PERMISSION_NET_MCP")]
	PermissionNetMcp = 2,
	#[serde(rename = "PERMISSION_NET_GENERAL")]
	PermissionNetGeneral = 3,
	#[serde(rename = "PERMISSION_FS_READ_CONFIG")]
	PermissionFsReadConfig = 4,
	#[serde(rename = "PERMISSION_FS_WRITE_DATA")]
	PermissionFsWriteData = 5,
	#[serde(rename = "PERMISSION_PROCESS_SPAWN")]
	PermissionProcessSpawn = 6,
	#[serde(rename = "PERMISSION_ENV_READ")]
	PermissionEnvRead = 7,
	#[serde(rename = "PERMISSION_UI_CLIPBOARD")]
	PermissionUiClipboard = 8,
	#[serde(rename = "PERMISSION_UI_NOTIFY")]
	PermissionUiNotify = 9,
}

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum DataPolicy {
	#[default]
	#[serde(rename = "DATA_POLICY_UNSPECIFIED")]
	DataPolicyUnspecified = 0,
	#[serde(rename = "DATA_POLICY_EXPORT_THEN_PRESERVE")]
	DataPolicyExportThenPreserve = 1,
	#[serde(rename = "DATA_POLICY_EXPORT_THEN_DELETE")]
	DataPolicyExportThenDelete = 2,
	#[serde(rename = "DATA_POLICY_NO_USER_DATA")]
	DataPolicyNoUserData = 3,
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
pub enum SensitivityLevel {
	#[default]
	#[serde(rename = "SENSITIVITY_LEVEL_UNSPECIFIED")]
	SensitivityLevelUnspecified = 0,
	#[serde(rename = "SENSITIVITY_LEVEL_PUBLIC")]
	SensitivityLevelPublic = 1,
	#[serde(rename = "SENSITIVITY_LEVEL_INTERNAL")]
	SensitivityLevelInternal = 2,
	#[serde(rename = "SENSITIVITY_LEVEL_CONFIDENTIAL")]
	SensitivityLevelConfidential = 3,
	#[serde(rename = "SENSITIVITY_LEVEL_RESTRICTED")]
	SensitivityLevelRestricted = 4,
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
pub struct AdviceEvidence {
    #[serde(rename = "source")]
    pub source: String,
    #[serde(rename = "field")]
    pub field: String,
    #[serde(rename = "detail")]
    pub detail: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Advice {
    #[serde(rename = "advice_id")]
    pub advice_id: String,
    #[serde(rename = "kind")]
    pub kind: AdviceKind,
    #[serde(rename = "intent")]
    pub intent: AdviceIntent,
    #[serde(rename = "summary")]
    pub summary: String,
    #[serde(rename = "rationale")]
    pub rationale: String,
    #[serde(rename = "confidence")]
    pub confidence: f64,
    #[serde(rename = "evidence")]
    pub evidence: Vec<AdviceEvidence>,
    #[serde(rename = "expires_at")]
    pub expires_at: String,
    #[serde(rename = "masking_policy_id")]
    pub masking_policy_id: String,
    #[serde(rename = "suggested_sql")]
    pub suggested_sql: String,
    #[serde(rename = "execution_mode")]
    pub execution_mode: ExecutionMode,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AdviceRequest {
    #[serde(rename = "session_id")]
    pub session_id: String,
    #[serde(rename = "kinds")]
    pub kinds: Vec<AdviceKind>,
    #[serde(rename = "sql")]
    pub sql: String,
    #[serde(rename = "profile_id")]
    pub profile_id: String,
    #[serde(rename = "execution_mode")]
    pub execution_mode: ExecutionMode,
    #[serde(rename = "max_results")]
    pub max_results: i32,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AdviceResponse {
    #[serde(rename = "advices")]
    pub advices: Vec<Advice>,
    #[serde(rename = "executable")]
    pub executable: bool,
    #[serde(rename = "note")]
    pub note: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AdviceSafetyCheck {
    #[serde(rename = "check_id")]
    pub check_id: String,
    #[serde(rename = "executable")]
    pub executable: bool,
    #[serde(rename = "all_suggest")]
    pub all_suggest: bool,
    #[serde(rename = "compliant")]
    pub compliant: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ConfirmCredential {
    #[serde(rename = "credential_id")]
    pub credential_id: String,
    #[serde(rename = "issued_at")]
    pub issued_at: String,
    #[serde(rename = "expire_at")]
    pub expire_at: String,
    #[serde(rename = "source")]
    pub source: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AdviceAudit {
    #[serde(rename = "advice_id")]
    pub advice_id: String,
    #[serde(rename = "executed_at")]
    pub executed_at: String,
    #[serde(rename = "executor")]
    pub executor: String,
    #[serde(rename = "executed")]
    pub executed: bool,
    #[serde(rename = "result")]
    pub result: String,
    #[serde(rename = "was_confirm")]
    pub was_confirm: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AdviceExecutionCheck {
    #[serde(rename = "check_id")]
    pub check_id: String,
    #[serde(rename = "executable")]
    pub executable: bool,
    #[serde(rename = "all_suggest")]
    pub all_suggest: bool,
    #[serde(rename = "no_batch_authorized")]
    pub no_batch_authorized: bool,
    #[serde(rename = "credential_only_when_confirmed")]
    pub credential_only_when_confirmed: bool,
    #[serde(rename = "compliant")]
    pub compliant: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SignatureEnvelope {
    #[serde(rename = "payload_type")]
    pub payload_type: String,
    #[serde(rename = "payload")]
    pub payload: String,
    #[serde(rename = "signature")]
    pub signature: String,
    #[serde(rename = "key_id")]
    pub key_id: String,
    #[serde(rename = "algorithm")]
    pub algorithm: SignatureAlgorithm,
    #[serde(rename = "artifact_digest")]
    pub artifact_digest: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SBOMReference {
    #[serde(rename = "format")]
    pub format: String,
    #[serde(rename = "uri")]
    pub uri: String,
    #[serde(rename = "digest")]
    pub digest: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ProvenanceAssertion {
    #[serde(rename = "builder_id")]
    pub builder_id: String,
    #[serde(rename = "source_repository")]
    pub source_repository: String,
    #[serde(rename = "source_ref")]
    pub source_ref: String,
    #[serde(rename = "build_invocation")]
    pub build_invocation: String,
    #[serde(rename = "material_digests")]
    pub material_digests: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct AttestationBundle {
    #[serde(rename = "artifact_name")]
    pub artifact_name: String,
    #[serde(rename = "artifact_version")]
    pub artifact_version: String,
    #[serde(rename = "signature")]
    pub signature: SignatureEnvelope,
    #[serde(rename = "sbom")]
    pub sbom: SBOMReference,
    #[serde(rename = "provenance")]
    pub provenance: ProvenanceAssertion,
    #[serde(rename = "directory_digest")]
    pub directory_digest: String,
    #[serde(rename = "status")]
    pub status: VerificationStatus,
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
    #[serde(rename = "fallback_hint")]
    pub fallback_hint: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CatalogNode {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "type")]
    pub r#type: NodeType,
    #[serde(rename = "qualified_name")]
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
    #[serde(rename = "captured_at_unix")]
    pub captured_at_unix: String,
    #[serde(rename = "roots")]
    pub roots: Vec<CatalogNode>,
    #[serde(rename = "column_keys")]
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
    #[serde(rename = "session_id")]
    pub session_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ListTablesRequest {
    #[serde(rename = "session_id")]
    pub session_id: String,
    #[serde(rename = "database")]
    pub database: String,
    #[serde(rename = "schema")]
    pub schema: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ListColumnsRequest {
    #[serde(rename = "session_id")]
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
    #[serde(rename = "left_snapshot_id")]
    pub left_snapshot_id: String,
    #[serde(rename = "right_snapshot_id")]
    pub right_snapshot_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct DiffResponse {
    #[serde(rename = "statements")]
    pub statements: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ColumnSummary {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "type_name")]
    pub type_name: String,
    #[serde(rename = "nullable")]
    pub nullable: bool,
    #[serde(rename = "primary_key")]
    pub primary_key: bool,
    #[serde(rename = "comment")]
    pub comment: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ForeignKeySummary {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "columns")]
    pub columns: Vec<String>,
    #[serde(rename = "ref_table")]
    pub ref_table: String,
    #[serde(rename = "ref_columns")]
    pub ref_columns: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct TableSummary {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "schema")]
    pub schema: String,
    #[serde(rename = "columns")]
    pub columns: Vec<ColumnSummary>,
    #[serde(rename = "foreign_keys")]
    pub foreign_keys: Vec<ForeignKeySummary>,
    #[serde(rename = "priority")]
    pub priority: TablePriority,
    #[serde(rename = "truncated_columns")]
    pub truncated_columns: u32,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SampleConstraint {
    #[serde(rename = "max_rows")]
    pub max_rows: u32,
    #[serde(rename = "max_cell_bytes")]
    pub max_cell_bytes: u32,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ContextRequest {
    #[serde(rename = "connection_id")]
    pub connection_id: String,
    #[serde(rename = "schema")]
    pub schema: String,
    #[serde(rename = "tables")]
    pub tables: Vec<String>,
    #[serde(rename = "token_budget")]
    pub token_budget: u32,
    #[serde(rename = "include_comments")]
    pub include_comments: bool,
    #[serde(rename = "sample")]
    pub sample: SampleConstraint,
    #[serde(rename = "priority_overrides")]
    pub priority_overrides: std::collections::HashMap<String, TablePriority>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Truncation {
    #[serde(rename = "reason")]
    pub reason: TruncationReason,
    #[serde(rename = "detail")]
    pub detail: String,
    #[serde(rename = "affected")]
    pub affected: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ContextPack {
    #[serde(rename = "tables")]
    pub tables: Vec<TableSummary>,
    #[serde(rename = "estimated_tokens")]
    pub estimated_tokens: u32,
    #[serde(rename = "truncations")]
    pub truncations: Vec<Truncation>,
    #[serde(rename = "schema_fingerprint")]
    pub schema_fingerprint: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct BuildContextRequest {
    #[serde(rename = "request")]
    pub request: ContextRequest,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct BuildContextResponse {
    #[serde(rename = "pack")]
    pub pack: ContextPack,
    #[serde(rename = "error")]
    pub error: Error,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct DeprecationInfo {
    #[serde(rename = "contract")]
    pub contract: String,
    #[serde(rename = "phase")]
    pub phase: RetirementPhase,
    #[serde(rename = "deprecated_in")]
    pub deprecated_in: String,
    #[serde(rename = "sunset_version")]
    pub sunset_version: String,
    #[serde(rename = "successor")]
    pub successor: String,
    #[serde(rename = "reason")]
    pub reason: String,
    #[serde(rename = "migration")]
    pub migration: String,
    #[serde(rename = "consumers")]
    pub consumers: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct RetirementReport {
    #[serde(rename = "entries")]
    pub entries: Vec<DeprecationInfo>,
    #[serde(rename = "compliant")]
    pub compliant: bool,
    #[serde(rename = "violations")]
    pub violations: Vec<String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct LicenseSpec {
    #[serde(rename = "kind")]
    pub kind: LicenseKind,
    #[serde(rename = "spdx_expression")]
    pub spdx_expression: String,
    #[serde(rename = "commercial_sku")]
    pub commercial_sku: String,
    #[serde(rename = "seat_limit")]
    pub seat_limit: String,
    #[serde(rename = "trial_ends_at")]
    pub trial_ends_at: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct LicenseCheckRequest {
    #[serde(rename = "license")]
    pub license: LicenseSpec,
    #[serde(rename = "stage")]
    pub stage: LicenseCheckStage,
    #[serde(rename = "device_hash")]
    pub device_hash: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct LicenseCheckResponse {
    #[serde(rename = "allowed")]
    pub allowed: bool,
    #[serde(rename = "reason")]
    pub reason: String,
    #[serde(rename = "grace_ends_at")]
    pub grace_ends_at: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct MeteringEvent {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "version")]
    pub version: String,
    #[serde(rename = "feature")]
    pub feature: String,
    #[serde(rename = "count")]
    pub count: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "device_hash")]
    pub device_hash: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct MeteringBatch {
    #[serde(rename = "events")]
    pub events: Vec<MeteringEvent>,
    #[serde(rename = "batch_id")]
    pub batch_id: String,
    #[serde(rename = "aggregated_at")]
    pub aggregated_at: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementStatementRequest {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "cursor")]
    pub cursor: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementLine {
    #[serde(rename = "feature")]
    pub feature: String,
    #[serde(rename = "units")]
    pub units: String,
    #[serde(rename = "amount_minor")]
    pub amount_minor: String,
    #[serde(rename = "currency")]
    pub currency: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementStatement {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "lines")]
    pub lines: Vec<SettlementLine>,
    #[serde(rename = "total_minor")]
    pub total_minor: String,
    #[serde(rename = "currency")]
    pub currency: String,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementRequest {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "idempotency_key")]
    pub idempotency_key: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementResponse {
    #[serde(rename = "status")]
    pub status: SettlementStatus,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
    #[serde(rename = "settled_at")]
    pub settled_at: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct RegionRoute {
    #[serde(rename = "region_code")]
    pub region_code: String,
    #[serde(rename = "settlement_entity")]
    pub settlement_entity: String,
    #[serde(rename = "delivery_mode")]
    pub delivery_mode: DeliveryMode,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct TaxProfile {
    #[serde(rename = "region_code")]
    pub region_code: String,
    #[serde(rename = "tax_id")]
    pub tax_id: String,
    #[serde(rename = "tax_rate")]
    pub tax_rate: f64,
    #[serde(rename = "tax_kind")]
    pub tax_kind: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct InvoiceRef {
    #[serde(rename = "invoice_id")]
    pub invoice_id: String,
    #[serde(rename = "currency")]
    pub currency: Currency,
    #[serde(rename = "issued_at")]
    pub issued_at: String,
    #[serde(rename = "document_url")]
    pub document_url: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementRequestV11 {
    #[serde(rename = "base")]
    pub base: SettlementRequest,
    #[serde(rename = "route")]
    pub route: RegionRoute,
    #[serde(rename = "tax")]
    pub tax: TaxProfile,
    #[serde(rename = "invoice")]
    pub invoice: InvoiceRef,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct RegionComplianceCheck {
    #[serde(rename = "region_code")]
    pub region_code: String,
    #[serde(rename = "route")]
    pub route: RegionRoute,
    #[serde(rename = "tax")]
    pub tax: TaxProfile,
    #[serde(rename = "consistent")]
    pub consistent: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementStatementRequestV1 {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "cursor")]
    pub cursor: String,
    #[serde(rename = "sandbox")]
    pub sandbox: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementStatementResponseV1 {
    #[serde(rename = "settlement")]
    pub settlement: SettlementStatementRequestV1,
    #[serde(rename = "status")]
    pub status: SettlementStatus,
    #[serde(rename = "lines")]
    pub lines: Vec<SettlementLine>,
    #[serde(rename = "total_minor")]
    pub total_minor: String,
    #[serde(rename = "currency")]
    pub currency: String,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
    #[serde(rename = "mismatch")]
    pub mismatch: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementRequestV1 {
    #[serde(rename = "base")]
    pub base: SettlementRequest,
    #[serde(rename = "route")]
    pub route: RegionRoute,
    #[serde(rename = "tax")]
    pub tax: TaxProfile,
    #[serde(rename = "invoice")]
    pub invoice: InvoiceRef,
    #[serde(rename = "sandbox")]
    pub sandbox: bool,
    #[serde(rename = "idempotency_key")]
    pub idempotency_key: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementRefundRequest {
    #[serde(rename = "base")]
    pub base: SettlementRequest,
    #[serde(rename = "dispute_reason")]
    pub dispute_reason: String,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SettlementRefundResponse {
    #[serde(rename = "status")]
    pub status: SettlementStatus,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
    #[serde(rename = "settled_at")]
    pub settled_at: String,
    #[serde(rename = "resolved_by_external")]
    pub resolved_by_external: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ReconcileRequest {
    #[serde(rename = "plugin_id")]
    pub plugin_id: String,
    #[serde(rename = "period")]
    pub period: String,
    #[serde(rename = "external_ref")]
    pub external_ref: String,
    #[serde(rename = "sandbox")]
    pub sandbox: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ReconcileResponse {
    #[serde(rename = "consistent")]
    pub consistent: bool,
    #[serde(rename = "mismatched_features")]
    pub mismatched_features: String,
    #[serde(rename = "reason")]
    pub reason: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct EmbeddedAbiHeader {
    #[serde(rename = "abi_version")]
    pub abi_version: u32,
    #[serde(rename = "min_abi_version")]
    pub min_abi_version: u32,
    #[serde(rename = "target_triple")]
    pub target_triple: String,
    #[serde(rename = "capability_revision")]
    pub capability_revision: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct EmbeddedExport {
    #[serde(rename = "symbol")]
    pub symbol: String,
    #[serde(rename = "capability")]
    pub capability: String,
    #[serde(rename = "signature")]
    pub signature: String,
    #[serde(rename = "pure")]
    pub pure: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct EmbeddedMemoryContract {
    #[serde(rename = "ownership")]
    pub ownership: String,
    #[serde(rename = "encoding")]
    pub encoding: String,
    #[serde(rename = "max_request_bytes")]
    pub max_request_bytes: u32,
    #[serde(rename = "max_response_bytes")]
    pub max_response_bytes: u32,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct EmbeddedAbiDescriptor {
    #[serde(rename = "header")]
    pub header: EmbeddedAbiHeader,
    #[serde(rename = "exports")]
    pub exports: Vec<EmbeddedExport>,
    #[serde(rename = "memory")]
    pub memory: EmbeddedMemoryContract,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct HostConstraint {
    #[serde(rename = "version_range")]
    pub version_range: String,
    #[serde(rename = "protocol")]
    pub protocol: ExtensionProtocol,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Entrypoint {
    #[serde(rename = "type")]
    pub r#type: EntrypointType,
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "impl")]
    pub r#impl: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ExtensionRequires {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "version")]
    pub version: String,
    #[serde(rename = "optional")]
    pub optional: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct UninstallPolicy {
    #[serde(rename = "data_policy")]
    pub data_policy: DataPolicy,
    #[serde(rename = "requires_no_active_connection")]
    pub requires_no_active_connection: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ExtensionMetadata {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "version")]
    pub version: String,
    #[serde(rename = "vendor")]
    pub vendor: String,
    #[serde(rename = "license")]
    pub license: String,
    #[serde(rename = "description")]
    pub description: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ExtensionSpec {
    #[serde(rename = "host")]
    pub host: HostConstraint,
    #[serde(rename = "runtime")]
    pub runtime: ExtensionRuntime,
    #[serde(rename = "entrypoints")]
    pub entrypoints: Vec<Entrypoint>,
    #[serde(rename = "permissions")]
    pub permissions: Vec<Permission>,
    #[serde(rename = "requires")]
    pub requires: Vec<ExtensionRequires>,
    #[serde(rename = "uninstall")]
    pub uninstall: UninstallPolicy,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ExtensionManifest {
    #[serde(rename = "api_version")]
    pub api_version: String,
    #[serde(rename = "kind")]
    pub kind: ExtensionKind,
    #[serde(rename = "metadata")]
    pub metadata: ExtensionMetadata,
    #[serde(rename = "spec")]
    pub spec: ExtensionSpec,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Column {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "type")]
    pub r#type: String,
    #[serde(rename = "nullable")]
    pub nullable: bool,
    #[serde(rename = "is_primary_key")]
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
    #[serde(rename = "null_value")]
    pub null_value: String,
    #[serde(rename = "string_value")]
    pub string_value: String,
    #[serde(rename = "int_value")]
    pub int_value: String,
    #[serde(rename = "uint_value")]
    pub uint_value: String,
    #[serde(rename = "double_value")]
    pub double_value: f64,
    #[serde(rename = "bool_value")]
    pub bool_value: bool,
    #[serde(rename = "bytes_value")]
    pub bytes_value: Vec<u8>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_null_value")]
    pub value_null_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_string_value")]
    pub value_string_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_int_value")]
    pub value_int_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_uint_value")]
    pub value_uint_value: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_double_value")]
    pub value_double_value: Option<f64>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_bool_value")]
    pub value_bool_value: Option<bool>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[serde(rename = "Value_bytes_value")]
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
    #[serde(rename = "start_cursor")]
    pub start_cursor: Vec<String>,
    #[serde(rename = "end_cursor")]
    pub end_cursor: Vec<String>,
    #[serde(rename = "has_more")]
    pub has_more: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct QueryPageRequest {
    #[serde(rename = "session_id")]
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
    #[serde(rename = "key_columns")]
    pub key_columns: Vec<Column>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolDescriptor {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "description")]
    pub description: String,
    #[serde(rename = "input_schema")]
    pub input_schema: Vec<u8>,
    #[serde(rename = "output_schema")]
    pub output_schema: Vec<u8>,
    #[serde(rename = "requires_confirm")]
    pub requires_confirm: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolCall {
    #[serde(rename = "name")]
    pub name: String,
    #[serde(rename = "arguments")]
    pub arguments: Vec<u8>,
    #[serde(rename = "confirm_token")]
    pub confirm_token: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ToolResult {
    #[serde(rename = "is_error")]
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
pub struct SemanticColumn {
    #[serde(rename = "schema")]
    pub schema: String,
    #[serde(rename = "table")]
    pub table: String,
    #[serde(rename = "column")]
    pub column: String,
    #[serde(rename = "sensitivity")]
    pub sensitivity: SensitivityLevel,
    #[serde(rename = "masking_policy_id")]
    pub masking_policy_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SemanticProfile {
    #[serde(rename = "profile_id")]
    pub profile_id: String,
    #[serde(rename = "version")]
    pub version: i32,
    #[serde(rename = "columns")]
    pub columns: Vec<SemanticColumn>,
    #[serde(rename = "source")]
    pub source: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SemanticMaskingCheck {
    #[serde(rename = "profile_id")]
    pub profile_id: String,
    #[serde(rename = "masking_policy_id")]
    pub masking_policy_id: String,
    #[serde(rename = "sensitivity")]
    pub sensitivity: SensitivityLevel,
    #[serde(rename = "consistent")]
    pub consistent: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ConnectionSpec {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "kind")]
    pub kind: DatabaseKind,
    #[serde(rename = "dsn")]
    pub dsn: String,
    #[serde(rename = "display_name")]
    pub display_name: String,
    #[serde(rename = "options")]
    pub options: std::collections::HashMap<String, String>,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct SessionHandle {
    #[serde(rename = "id")]
    pub id: String,
    #[serde(rename = "connection_id")]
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
    #[serde(rename = "session_id")]
    pub session_id: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct CloseSessionResponse {
}
