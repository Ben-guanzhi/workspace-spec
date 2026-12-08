// Code generated from workspace-spec @ 5b8373c97e86ec5a7e86e1feae63a7f32bb06abd. DO NOT EDIT.
package spec

import "strconv"

type AdviceKind int32

const (
	ADVICE_KIND_UNSPECIFIED = 0
	ADVICE_KIND_QUERY       = 1
	ADVICE_KIND_MASK        = 2
	ADVICE_KIND_INDEX       = 3
)

// AdviceKind_name maps an enum value to its contract name.
var AdviceKind_name = map[int32]string{
	0: "ADVICE_KIND_UNSPECIFIED",
	1: "ADVICE_KIND_QUERY",
	2: "ADVICE_KIND_MASK",
	3: "ADVICE_KIND_INDEX",
}

type AdviceIntent int32

const (
	ADVICE_INTENT_UNSPECIFIED = 0
	ADVICE_INTENT_SUGGEST     = 1
)

// AdviceIntent_name maps an enum value to its contract name.
var AdviceIntent_name = map[int32]string{
	0: "ADVICE_INTENT_UNSPECIFIED",
	1: "ADVICE_INTENT_SUGGEST",
}

type ExecutionMode int32

const (
	ADVICE_EXECUTION_SUGGEST = 0
	ADVICE_EXECUTION_CONFIRM = 1
)

// ExecutionMode_name maps an enum value to its contract name.
var ExecutionMode_name = map[int32]string{
	0: "ADVICE_EXECUTION_SUGGEST",
	1: "ADVICE_EXECUTION_CONFIRM",
}

type SignatureAlgorithm int32

const (
	SIGNATURE_ALGORITHM_UNSPECIFIED       = 0
	SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256 = 1
	SIGNATURE_ALGORITHM_COSIGN_RSA_PSS    = 2
	SIGNATURE_ALGORITHM_IN_TOTO_DSSE      = 3
	SIGNATURE_ALGORITHM_ED25519           = 4
)

// SignatureAlgorithm_name maps an enum value to its contract name.
var SignatureAlgorithm_name = map[int32]string{
	0: "SIGNATURE_ALGORITHM_UNSPECIFIED",
	1: "SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256",
	2: "SIGNATURE_ALGORITHM_COSIGN_RSA_PSS",
	3: "SIGNATURE_ALGORITHM_IN_TOTO_DSSE",
	4: "SIGNATURE_ALGORITHM_ED25519",
}

type VerificationStatus int32

const (
	VERIFICATION_STATUS_UNSPECIFIED = 0
	VERIFICATION_STATUS_VERIFIED    = 1
	VERIFICATION_STATUS_UNSIGNED    = 2
	VERIFICATION_STATUS_INVALID     = 3
	VERIFICATION_STATUS_UNVERIFIED  = 4
)

// VerificationStatus_name maps an enum value to its contract name.
var VerificationStatus_name = map[int32]string{
	0: "VERIFICATION_STATUS_UNSPECIFIED",
	1: "VERIFICATION_STATUS_VERIFIED",
	2: "VERIFICATION_STATUS_UNSIGNED",
	3: "VERIFICATION_STATUS_INVALID",
	4: "VERIFICATION_STATUS_UNVERIFIED",
}

type Capability int32

const (
	CAPABILITY_UNSPECIFIED    = 0
	CAPABILITY_PACKAGE_READER = 1
	CAPABILITY_JOB_READER     = 2
	CAPABILITY_SYNONYM_READER = 3
	CAPABILITY_KEYSET_PAGING  = 4
	CAPABILITY_SCHEMA_DIFF    = 5
	CAPABILITY_SQL_FORMAT     = 6
	CAPABILITY_SQL_RISK       = 7
	CAPABILITY_MASKING        = 8
	CAPABILITY_DATA_GEN       = 9
)

// Capability_name maps an enum value to its contract name.
var Capability_name = map[int32]string{
	0: "CAPABILITY_UNSPECIFIED",
	1: "CAPABILITY_PACKAGE_READER",
	2: "CAPABILITY_JOB_READER",
	3: "CAPABILITY_SYNONYM_READER",
	4: "CAPABILITY_KEYSET_PAGING",
	5: "CAPABILITY_SCHEMA_DIFF",
	6: "CAPABILITY_SQL_FORMAT",
	7: "CAPABILITY_SQL_RISK",
	8: "CAPABILITY_MASKING",
	9: "CAPABILITY_DATA_GEN",
}

type Code int32

const (
	CODE_UNSPECIFIED      = 0
	CODE_NOT_SUPPORTED    = 1
	CODE_INVALID_ARGUMENT = 2
	CODE_CONNECTION       = 3
	CODE_RISK_REJECTED    = 4
	CODE_INTERNAL         = 5
)

// Code_name maps an enum value to its contract name.
var Code_name = map[int32]string{
	0: "CODE_UNSPECIFIED",
	1: "CODE_NOT_SUPPORTED",
	2: "CODE_INVALID_ARGUMENT",
	3: "CODE_CONNECTION",
	4: "CODE_RISK_REJECTED",
	5: "CODE_INTERNAL",
}

type NodeType int32

const (
	NODE_TYPE_UNSPECIFIED = 0
	NODE_TYPE_DATABASE    = 1
	NODE_TYPE_SCHEMA      = 2
	NODE_TYPE_TABLE       = 3
	NODE_TYPE_VIEW        = 4
	NODE_TYPE_COLUMN      = 5
	NODE_TYPE_INDEX       = 6
	NODE_TYPE_PROCEDURE   = 7
)

// NodeType_name maps an enum value to its contract name.
var NodeType_name = map[int32]string{
	0: "NODE_TYPE_UNSPECIFIED",
	1: "NODE_TYPE_DATABASE",
	2: "NODE_TYPE_SCHEMA",
	3: "NODE_TYPE_TABLE",
	4: "NODE_TYPE_VIEW",
	5: "NODE_TYPE_COLUMN",
	6: "NODE_TYPE_INDEX",
	7: "NODE_TYPE_PROCEDURE",
}

type TablePriority int32

const (
	TABLE_PRIORITY_UNSPECIFIED = 0
	TABLE_PRIORITY_CORE        = 1
	TABLE_PRIORITY_NORMAL      = 2
	TABLE_PRIORITY_AUXILIARY   = 3
)

// TablePriority_name maps an enum value to its contract name.
var TablePriority_name = map[int32]string{
	0: "TABLE_PRIORITY_UNSPECIFIED",
	1: "TABLE_PRIORITY_CORE",
	2: "TABLE_PRIORITY_NORMAL",
	3: "TABLE_PRIORITY_AUXILIARY",
}

type TruncationReason int32

const (
	TRUNCATION_REASON_UNSPECIFIED  = 0
	TRUNCATION_REASON_TABLES       = 1
	TRUNCATION_REASON_COLUMNS      = 2
	TRUNCATION_REASON_COMMENTS     = 3
	TRUNCATION_REASON_FOREIGN_KEYS = 4
)

// TruncationReason_name maps an enum value to its contract name.
var TruncationReason_name = map[int32]string{
	0: "TRUNCATION_REASON_UNSPECIFIED",
	1: "TRUNCATION_REASON_TABLES",
	2: "TRUNCATION_REASON_COLUMNS",
	3: "TRUNCATION_REASON_COMMENTS",
	4: "TRUNCATION_REASON_FOREIGN_KEYS",
}

type RetirementPhase int32

const (
	RETIREMENT_PHASE_UNSPECIFIED = 0
	RETIREMENT_PHASE_ACTIVE      = 1
	RETIREMENT_PHASE_DEPRECATED  = 2
	RETIREMENT_PHASE_SUNSET      = 3
	RETIREMENT_PHASE_RETIRED     = 4
)

// RetirementPhase_name maps an enum value to its contract name.
var RetirementPhase_name = map[int32]string{
	0: "RETIREMENT_PHASE_UNSPECIFIED",
	1: "RETIREMENT_PHASE_ACTIVE",
	2: "RETIREMENT_PHASE_DEPRECATED",
	3: "RETIREMENT_PHASE_SUNSET",
	4: "RETIREMENT_PHASE_RETIRED",
}

type LicenseKind int32

const (
	LICENSE_KIND_UNSPECIFIED = 0
	LICENSE_KIND_PER_SEAT    = 1
	LICENSE_KIND_SITE        = 2
	LICENSE_KIND_OEM         = 3
	LICENSE_KIND_TRIAL       = 4
)

// LicenseKind_name maps an enum value to its contract name.
var LicenseKind_name = map[int32]string{
	0: "LICENSE_KIND_UNSPECIFIED",
	1: "LICENSE_KIND_PER_SEAT",
	2: "LICENSE_KIND_SITE",
	3: "LICENSE_KIND_OEM",
	4: "LICENSE_KIND_TRIAL",
}

type LicenseCheckStage int32

const (
	LICENSE_CHECK_STAGE_UNSPECIFIED = 0
	LICENSE_CHECK_STAGE_INSTALL     = 1
	LICENSE_CHECK_STAGE_RUNTIME     = 2
	LICENSE_CHECK_STAGE_GRACE       = 3
)

// LicenseCheckStage_name maps an enum value to its contract name.
var LicenseCheckStage_name = map[int32]string{
	0: "LICENSE_CHECK_STAGE_UNSPECIFIED",
	1: "LICENSE_CHECK_STAGE_INSTALL",
	2: "LICENSE_CHECK_STAGE_RUNTIME",
	3: "LICENSE_CHECK_STAGE_GRACE",
}

type SettlementStatus int32

const (
	SETTLEMENT_STATUS_UNSPECIFIED = 0
	SETTLEMENT_STATUS_PENDING     = 1
	SETTLEMENT_STATUS_SETTLED     = 2
	SETTLEMENT_STATUS_DISPUTED    = 3
)

// SettlementStatus_name maps an enum value to its contract name.
var SettlementStatus_name = map[int32]string{
	0: "SETTLEMENT_STATUS_UNSPECIFIED",
	1: "SETTLEMENT_STATUS_PENDING",
	2: "SETTLEMENT_STATUS_SETTLED",
	3: "SETTLEMENT_STATUS_DISPUTED",
}

type Currency int32

const (
	CURRENCY_UNSPECIFIED = 0
	CURRENCY_CNY         = 1
	CURRENCY_USD         = 2
	CURRENCY_EUR         = 3
	CURRENCY_JPY         = 4
	CURRENCY_GBP         = 5
)

// Currency_name maps an enum value to its contract name.
var Currency_name = map[int32]string{
	0: "CURRENCY_UNSPECIFIED",
	1: "CURRENCY_CNY",
	2: "CURRENCY_USD",
	3: "CURRENCY_EUR",
	4: "CURRENCY_JPY",
	5: "CURRENCY_GBP",
}

type DeliveryMode int32

const (
	DELIVERY_MODE_UNSPECIFIED = 0
	DELIVERY_MODE_ELECTRONIC  = 1
	DELIVERY_MODE_PAPER       = 2
	DELIVERY_MODE_NONE        = 3
)

// DeliveryMode_name maps an enum value to its contract name.
var DeliveryMode_name = map[int32]string{
	0: "DELIVERY_MODE_UNSPECIFIED",
	1: "DELIVERY_MODE_ELECTRONIC",
	2: "DELIVERY_MODE_PAPER",
	3: "DELIVERY_MODE_NONE",
}

type EmbeddedTarget int32

const (
	EMBEDDED_TARGET_UNSPECIFIED = 0
	EMBEDDED_TARGET_IN_TREE     = 1
	EMBEDDED_TARGET_SIDECAR     = 2
	EMBEDDED_TARGET_CGO         = 3
	EMBEDDED_TARGET_WASM        = 4
)

// EmbeddedTarget_name maps an enum value to its contract name.
var EmbeddedTarget_name = map[int32]string{
	0: "EMBEDDED_TARGET_UNSPECIFIED",
	1: "EMBEDDED_TARGET_IN_TREE",
	2: "EMBEDDED_TARGET_SIDECAR",
	3: "EMBEDDED_TARGET_CGO",
	4: "EMBEDDED_TARGET_WASM",
}

type EmbeddedAbiError int32

const (
	EMBEDDED_ERR_UNSPECIFIED         = 0
	EMBEDDED_ERR_ABI_MISMATCH        = 1
	EMBEDDED_ERR_UNKNOWN_SYMBOL      = 2
	EMBEDDED_ERR_TOO_LARGE           = 3
	EMBEDDED_ERR_CAPABILITY_NOT_PURE = 4
	EMBEDDED_ERR_INTERNAL            = 5
)

// EmbeddedAbiError_name maps an enum value to its contract name.
var EmbeddedAbiError_name = map[int32]string{
	0: "EMBEDDED_ERR_UNSPECIFIED",
	1: "EMBEDDED_ERR_ABI_MISMATCH",
	2: "EMBEDDED_ERR_UNKNOWN_SYMBOL",
	3: "EMBEDDED_ERR_TOO_LARGE",
	4: "EMBEDDED_ERR_CAPABILITY_NOT_PURE",
	5: "EMBEDDED_ERR_INTERNAL",
}

type ExtensionKind int32

const (
	EXTENSION_KIND_UNSPECIFIED = 0
	EXTENSION_KIND_EXTENSION   = 1
	EXTENSION_KIND_PLUGIN      = 2
	EXTENSION_KIND_TOOL        = 3
)

// ExtensionKind_name maps an enum value to its contract name.
var ExtensionKind_name = map[int32]string{
	0: "EXTENSION_KIND_UNSPECIFIED",
	1: "EXTENSION_KIND_EXTENSION",
	2: "EXTENSION_KIND_PLUGIN",
	3: "EXTENSION_KIND_TOOL",
}

type ExtensionRuntime int32

const (
	EXTENSION_RUNTIME_UNSPECIFIED = 0
	EXTENSION_RUNTIME_INPROC      = 1
	EXTENSION_RUNTIME_WASM        = 2
	EXTENSION_RUNTIME_PROCESS     = 3
)

// ExtensionRuntime_name maps an enum value to its contract name.
var ExtensionRuntime_name = map[int32]string{
	0: "EXTENSION_RUNTIME_UNSPECIFIED",
	1: "EXTENSION_RUNTIME_INPROC",
	2: "EXTENSION_RUNTIME_WASM",
	3: "EXTENSION_RUNTIME_PROCESS",
}

type ExtensionProtocol int32

const (
	EXTENSION_PROTOCOL_UNSPECIFIED = 0
	EXTENSION_PROTOCOL_PLUGIN_V2   = 1
	EXTENSION_PROTOCOL_PLUGIN_V3   = 2
	EXTENSION_PROTOCOL_MCP         = 3
	EXTENSION_PROTOCOL_LSP         = 4
	EXTENSION_PROTOCOL_HTTP_JSON   = 5
)

// ExtensionProtocol_name maps an enum value to its contract name.
var ExtensionProtocol_name = map[int32]string{
	0: "EXTENSION_PROTOCOL_UNSPECIFIED",
	1: "EXTENSION_PROTOCOL_PLUGIN_V2",
	2: "EXTENSION_PROTOCOL_PLUGIN_V3",
	3: "EXTENSION_PROTOCOL_MCP",
	4: "EXTENSION_PROTOCOL_LSP",
	5: "EXTENSION_PROTOCOL_HTTP_JSON",
}

type EntrypointType int32

const (
	ENTRYPOINT_TYPE_UNSPECIFIED             = 0
	ENTRYPOINT_TYPE_DIALECT_PROVIDER        = 1
	ENTRYPOINT_TYPE_CATALOG_OBJECT_PROVIDER = 2
	ENTRYPOINT_TYPE_CONNECTION_OPENER       = 3
	ENTRYPOINT_TYPE_GRID_RENDERER           = 4
	ENTRYPOINT_TYPE_CELL_EDITOR             = 5
	ENTRYPOINT_TYPE_RESULT_TRANSFORMER      = 6
	ENTRYPOINT_TYPE_IMPORTER                = 7
	ENTRYPOINT_TYPE_EXPORTER                = 8
	ENTRYPOINT_TYPE_SQL_ACTION              = 9
	ENTRYPOINT_TYPE_EDITOR_INTELLIGENCE     = 10
	ENTRYPOINT_TYPE_AI_TOOL_PROVIDER        = 11
	ENTRYPOINT_TYPE_UI_SKIN                 = 12
	ENTRYPOINT_TYPE_POLICY_ENFORCER         = 13
	ENTRYPOINT_TYPE_LOG_SINK                = 14
)

// EntrypointType_name maps an enum value to its contract name.
var EntrypointType_name = map[int32]string{
	0:  "ENTRYPOINT_TYPE_UNSPECIFIED",
	1:  "ENTRYPOINT_TYPE_DIALECT_PROVIDER",
	2:  "ENTRYPOINT_TYPE_CATALOG_OBJECT_PROVIDER",
	3:  "ENTRYPOINT_TYPE_CONNECTION_OPENER",
	4:  "ENTRYPOINT_TYPE_GRID_RENDERER",
	5:  "ENTRYPOINT_TYPE_CELL_EDITOR",
	6:  "ENTRYPOINT_TYPE_RESULT_TRANSFORMER",
	7:  "ENTRYPOINT_TYPE_IMPORTER",
	8:  "ENTRYPOINT_TYPE_EXPORTER",
	9:  "ENTRYPOINT_TYPE_SQL_ACTION",
	10: "ENTRYPOINT_TYPE_EDITOR_INTELLIGENCE",
	11: "ENTRYPOINT_TYPE_AI_TOOL_PROVIDER",
	12: "ENTRYPOINT_TYPE_UI_SKIN",
	13: "ENTRYPOINT_TYPE_POLICY_ENFORCER",
	14: "ENTRYPOINT_TYPE_LOG_SINK",
}

type Permission int32

const (
	PERMISSION_UNSPECIFIED    = 0
	PERMISSION_NET_DB         = 1
	PERMISSION_NET_MCP        = 2
	PERMISSION_NET_GENERAL    = 3
	PERMISSION_FS_READ_CONFIG = 4
	PERMISSION_FS_WRITE_DATA  = 5
	PERMISSION_PROCESS_SPAWN  = 6
	PERMISSION_ENV_READ       = 7
	PERMISSION_UI_CLIPBOARD   = 8
	PERMISSION_UI_NOTIFY      = 9
)

// Permission_name maps an enum value to its contract name.
var Permission_name = map[int32]string{
	0: "PERMISSION_UNSPECIFIED",
	1: "PERMISSION_NET_DB",
	2: "PERMISSION_NET_MCP",
	3: "PERMISSION_NET_GENERAL",
	4: "PERMISSION_FS_READ_CONFIG",
	5: "PERMISSION_FS_WRITE_DATA",
	6: "PERMISSION_PROCESS_SPAWN",
	7: "PERMISSION_ENV_READ",
	8: "PERMISSION_UI_CLIPBOARD",
	9: "PERMISSION_UI_NOTIFY",
}

type DataPolicy int32

const (
	DATA_POLICY_UNSPECIFIED          = 0
	DATA_POLICY_EXPORT_THEN_PRESERVE = 1
	DATA_POLICY_EXPORT_THEN_DELETE   = 2
	DATA_POLICY_NO_USER_DATA         = 3
)

// DataPolicy_name maps an enum value to its contract name.
var DataPolicy_name = map[int32]string{
	0: "DATA_POLICY_UNSPECIFIED",
	1: "DATA_POLICY_EXPORT_THEN_PRESERVE",
	2: "DATA_POLICY_EXPORT_THEN_DELETE",
	3: "DATA_POLICY_NO_USER_DATA",
}

type KeyKind int32

const (
	KEY_KIND_NOT_SEEKABLE = 0
	KEY_KIND_INTEGER      = 1
	KEY_KIND_TEXT         = 2
)

// KeyKind_name maps an enum value to its contract name.
var KeyKind_name = map[int32]string{
	0: "KEY_KIND_NOT_SEEKABLE",
	1: "KEY_KIND_INTEGER",
	2: "KEY_KIND_TEXT",
}

type Level int32

const (
	LEVEL_READ        = 0
	LEVEL_WRITE       = 1
	LEVEL_DESTRUCTIVE = 2
)

// Level_name maps an enum value to its contract name.
var Level_name = map[int32]string{
	0: "LEVEL_READ",
	1: "LEVEL_WRITE",
	2: "LEVEL_DESTRUCTIVE",
}

type SensitivityLevel int32

const (
	SENSITIVITY_LEVEL_UNSPECIFIED  = 0
	SENSITIVITY_LEVEL_PUBLIC       = 1
	SENSITIVITY_LEVEL_INTERNAL     = 2
	SENSITIVITY_LEVEL_CONFIDENTIAL = 3
	SENSITIVITY_LEVEL_RESTRICTED   = 4
)

// SensitivityLevel_name maps an enum value to its contract name.
var SensitivityLevel_name = map[int32]string{
	0: "SENSITIVITY_LEVEL_UNSPECIFIED",
	1: "SENSITIVITY_LEVEL_PUBLIC",
	2: "SENSITIVITY_LEVEL_INTERNAL",
	3: "SENSITIVITY_LEVEL_CONFIDENTIAL",
	4: "SENSITIVITY_LEVEL_RESTRICTED",
}

type DatabaseKind int32

const (
	DATABASE_KIND_UNSPECIFIED = 0
	DATABASE_KIND_MYSQL       = 1
	DATABASE_KIND_POSTGRES    = 2
	DATABASE_KIND_MSSQL       = 3
	DATABASE_KIND_ORACLE      = 4
	DATABASE_KIND_DM          = 5
	DATABASE_KIND_MONGO       = 6
	DATABASE_KIND_CLICKHOUSE  = 7
	DATABASE_KIND_DUCKDB      = 8
	DATABASE_KIND_TRINO       = 9
	DATABASE_KIND_REDIS       = 10
	DATABASE_KIND_SQLITE      = 11
	DATABASE_KIND_ORACLEDSN   = 12
)

// DatabaseKind_name maps an enum value to its contract name.
var DatabaseKind_name = map[int32]string{
	0:  "DATABASE_KIND_UNSPECIFIED",
	1:  "DATABASE_KIND_MYSQL",
	2:  "DATABASE_KIND_POSTGRES",
	3:  "DATABASE_KIND_MSSQL",
	4:  "DATABASE_KIND_ORACLE",
	5:  "DATABASE_KIND_DM",
	6:  "DATABASE_KIND_MONGO",
	7:  "DATABASE_KIND_CLICKHOUSE",
	8:  "DATABASE_KIND_DUCKDB",
	9:  "DATABASE_KIND_TRINO",
	10: "DATABASE_KIND_REDIS",
	11: "DATABASE_KIND_SQLITE",
	12: "DATABASE_KIND_ORACLEDSN",
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v AdviceKind) String() string {
	if n, ok := AdviceKind_name[int32(v)]; ok {
		return n
	}
	return "AdviceKind(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v AdviceIntent) String() string {
	if n, ok := AdviceIntent_name[int32(v)]; ok {
		return n
	}
	return "AdviceIntent(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v ExecutionMode) String() string {
	if n, ok := ExecutionMode_name[int32(v)]; ok {
		return n
	}
	return "ExecutionMode(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v SignatureAlgorithm) String() string {
	if n, ok := SignatureAlgorithm_name[int32(v)]; ok {
		return n
	}
	return "SignatureAlgorithm(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v VerificationStatus) String() string {
	if n, ok := VerificationStatus_name[int32(v)]; ok {
		return n
	}
	return "VerificationStatus(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v Capability) String() string {
	if n, ok := Capability_name[int32(v)]; ok {
		return n
	}
	return "Capability(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v Code) String() string {
	if n, ok := Code_name[int32(v)]; ok {
		return n
	}
	return "Code(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v NodeType) String() string {
	if n, ok := NodeType_name[int32(v)]; ok {
		return n
	}
	return "NodeType(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v TablePriority) String() string {
	if n, ok := TablePriority_name[int32(v)]; ok {
		return n
	}
	return "TablePriority(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v TruncationReason) String() string {
	if n, ok := TruncationReason_name[int32(v)]; ok {
		return n
	}
	return "TruncationReason(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v RetirementPhase) String() string {
	if n, ok := RetirementPhase_name[int32(v)]; ok {
		return n
	}
	return "RetirementPhase(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v LicenseKind) String() string {
	if n, ok := LicenseKind_name[int32(v)]; ok {
		return n
	}
	return "LicenseKind(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v LicenseCheckStage) String() string {
	if n, ok := LicenseCheckStage_name[int32(v)]; ok {
		return n
	}
	return "LicenseCheckStage(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v SettlementStatus) String() string {
	if n, ok := SettlementStatus_name[int32(v)]; ok {
		return n
	}
	return "SettlementStatus(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v Currency) String() string {
	if n, ok := Currency_name[int32(v)]; ok {
		return n
	}
	return "Currency(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v DeliveryMode) String() string {
	if n, ok := DeliveryMode_name[int32(v)]; ok {
		return n
	}
	return "DeliveryMode(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v EmbeddedTarget) String() string {
	if n, ok := EmbeddedTarget_name[int32(v)]; ok {
		return n
	}
	return "EmbeddedTarget(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v EmbeddedAbiError) String() string {
	if n, ok := EmbeddedAbiError_name[int32(v)]; ok {
		return n
	}
	return "EmbeddedAbiError(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v ExtensionKind) String() string {
	if n, ok := ExtensionKind_name[int32(v)]; ok {
		return n
	}
	return "ExtensionKind(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v ExtensionRuntime) String() string {
	if n, ok := ExtensionRuntime_name[int32(v)]; ok {
		return n
	}
	return "ExtensionRuntime(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v ExtensionProtocol) String() string {
	if n, ok := ExtensionProtocol_name[int32(v)]; ok {
		return n
	}
	return "ExtensionProtocol(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v EntrypointType) String() string {
	if n, ok := EntrypointType_name[int32(v)]; ok {
		return n
	}
	return "EntrypointType(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v Permission) String() string {
	if n, ok := Permission_name[int32(v)]; ok {
		return n
	}
	return "Permission(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v DataPolicy) String() string {
	if n, ok := DataPolicy_name[int32(v)]; ok {
		return n
	}
	return "DataPolicy(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v KeyKind) String() string {
	if n, ok := KeyKind_name[int32(v)]; ok {
		return n
	}
	return "KeyKind(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v Level) String() string {
	if n, ok := Level_name[int32(v)]; ok {
		return n
	}
	return "Level(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v SensitivityLevel) String() string {
	if n, ok := SensitivityLevel_name[int32(v)]; ok {
		return n
	}
	return "SensitivityLevel(" + strconv.Itoa(int(v)) + ")"
}

// String returns the contract name of the value, or "Name(n)" when unknown.
func (v DatabaseKind) String() string {
	if n, ok := DatabaseKind_name[int32(v)]; ok {
		return n
	}
	return "DatabaseKind(" + strconv.Itoa(int(v)) + ")"
}

// SignatureAlgorithm_wire_name maps an enum value to its wire literal.
var SignatureAlgorithm_wire_name = map[SignatureAlgorithm]string{
	SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256: "COSIGN_ECDSA_P256",
	SIGNATURE_ALGORITHM_COSIGN_RSA_PSS:    "COSIGN_RSA_PSS",
	SIGNATURE_ALGORITHM_IN_TOTO_DSSE:      "IN_TOTO_DSSE",
	SIGNATURE_ALGORITHM_ED25519:           "ED25519",
}

// SignatureAlgorithm_value maps a wire literal to its enum value.
var SignatureAlgorithm_value = map[string]SignatureAlgorithm{
	"COSIGN_ECDSA_P256": SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256,
	"COSIGN_RSA_PSS":    SIGNATURE_ALGORITHM_COSIGN_RSA_PSS,
	"IN_TOTO_DSSE":      SIGNATURE_ALGORITHM_IN_TOTO_DSSE,
	"ED25519":           SIGNATURE_ALGORITHM_ED25519,
}

// VerificationStatus_wire_name maps an enum value to its wire literal.
var VerificationStatus_wire_name = map[VerificationStatus]string{
	VERIFICATION_STATUS_VERIFIED:   "VERIFIED",
	VERIFICATION_STATUS_UNSIGNED:   "UNSIGNED",
	VERIFICATION_STATUS_INVALID:    "INVALID",
	VERIFICATION_STATUS_UNVERIFIED: "UNVERIFIED",
}

// VerificationStatus_value maps a wire literal to its enum value.
var VerificationStatus_value = map[string]VerificationStatus{
	"VERIFIED":   VERIFICATION_STATUS_VERIFIED,
	"UNSIGNED":   VERIFICATION_STATUS_UNSIGNED,
	"INVALID":    VERIFICATION_STATUS_INVALID,
	"UNVERIFIED": VERIFICATION_STATUS_UNVERIFIED,
}

// Code_wire_name maps an enum value to its wire literal.
var Code_wire_name = map[Code]string{
	CODE_NOT_SUPPORTED:    "NOT_SUPPORTED",
	CODE_INVALID_ARGUMENT: "INVALID_ARGUMENT",
	CODE_CONNECTION:       "CONNECTION",
	CODE_RISK_REJECTED:    "RISK_REJECTED",
	CODE_INTERNAL:         "INTERNAL",
}

// Code_value maps a wire literal to its enum value.
var Code_value = map[string]Code{
	"NOT_SUPPORTED":    CODE_NOT_SUPPORTED,
	"INVALID_ARGUMENT": CODE_INVALID_ARGUMENT,
	"CONNECTION":       CODE_CONNECTION,
	"RISK_REJECTED":    CODE_RISK_REJECTED,
	"INTERNAL":         CODE_INTERNAL,
}

// ExtensionKind_wire_name maps an enum value to its wire literal.
var ExtensionKind_wire_name = map[ExtensionKind]string{
	EXTENSION_KIND_EXTENSION: "extension",
	EXTENSION_KIND_PLUGIN:    "plugin",
	EXTENSION_KIND_TOOL:      "tool",
}

// ExtensionKind_value maps a wire literal to its enum value.
var ExtensionKind_value = map[string]ExtensionKind{
	"extension": EXTENSION_KIND_EXTENSION,
	"plugin":    EXTENSION_KIND_PLUGIN,
	"tool":      EXTENSION_KIND_TOOL,
}

// ExtensionRuntime_wire_name maps an enum value to its wire literal.
var ExtensionRuntime_wire_name = map[ExtensionRuntime]string{
	EXTENSION_RUNTIME_INPROC:  "inproc",
	EXTENSION_RUNTIME_WASM:    "wasm",
	EXTENSION_RUNTIME_PROCESS: "process",
}

// ExtensionRuntime_value maps a wire literal to its enum value.
var ExtensionRuntime_value = map[string]ExtensionRuntime{
	"inproc":  EXTENSION_RUNTIME_INPROC,
	"wasm":    EXTENSION_RUNTIME_WASM,
	"process": EXTENSION_RUNTIME_PROCESS,
}

// ExtensionProtocol_wire_name maps an enum value to its wire literal.
var ExtensionProtocol_wire_name = map[ExtensionProtocol]string{
	EXTENSION_PROTOCOL_PLUGIN_V2: "plugin/v2",
	EXTENSION_PROTOCOL_PLUGIN_V3: "plugin/v3",
	EXTENSION_PROTOCOL_MCP:       "mcp",
	EXTENSION_PROTOCOL_LSP:       "lsp",
	EXTENSION_PROTOCOL_HTTP_JSON: "http-json",
}

// ExtensionProtocol_value maps a wire literal to its enum value.
var ExtensionProtocol_value = map[string]ExtensionProtocol{
	"plugin/v2": EXTENSION_PROTOCOL_PLUGIN_V2,
	"plugin/v3": EXTENSION_PROTOCOL_PLUGIN_V3,
	"mcp":       EXTENSION_PROTOCOL_MCP,
	"lsp":       EXTENSION_PROTOCOL_LSP,
	"http-json": EXTENSION_PROTOCOL_HTTP_JSON,
}

// EntrypointType_wire_name maps an enum value to its wire literal.
var EntrypointType_wire_name = map[EntrypointType]string{
	ENTRYPOINT_TYPE_DIALECT_PROVIDER:        "dialect-provider",
	ENTRYPOINT_TYPE_CATALOG_OBJECT_PROVIDER: "catalog-object-provider",
	ENTRYPOINT_TYPE_CONNECTION_OPENER:       "connection-opener",
	ENTRYPOINT_TYPE_GRID_RENDERER:           "grid-renderer",
	ENTRYPOINT_TYPE_CELL_EDITOR:             "cell-editor",
	ENTRYPOINT_TYPE_RESULT_TRANSFORMER:      "result-transformer",
	ENTRYPOINT_TYPE_IMPORTER:                "importer",
	ENTRYPOINT_TYPE_EXPORTER:                "exporter",
	ENTRYPOINT_TYPE_SQL_ACTION:              "sql-action",
	ENTRYPOINT_TYPE_EDITOR_INTELLIGENCE:     "editor-intelligence",
	ENTRYPOINT_TYPE_AI_TOOL_PROVIDER:        "ai-tool-provider",
	ENTRYPOINT_TYPE_UI_SKIN:                 "ui-skin",
	ENTRYPOINT_TYPE_POLICY_ENFORCER:         "policy-enforcer",
	ENTRYPOINT_TYPE_LOG_SINK:                "log-sink",
}

// EntrypointType_value maps a wire literal to its enum value.
var EntrypointType_value = map[string]EntrypointType{
	"dialect-provider":        ENTRYPOINT_TYPE_DIALECT_PROVIDER,
	"catalog-object-provider": ENTRYPOINT_TYPE_CATALOG_OBJECT_PROVIDER,
	"connection-opener":       ENTRYPOINT_TYPE_CONNECTION_OPENER,
	"grid-renderer":           ENTRYPOINT_TYPE_GRID_RENDERER,
	"cell-editor":             ENTRYPOINT_TYPE_CELL_EDITOR,
	"result-transformer":      ENTRYPOINT_TYPE_RESULT_TRANSFORMER,
	"importer":                ENTRYPOINT_TYPE_IMPORTER,
	"exporter":                ENTRYPOINT_TYPE_EXPORTER,
	"sql-action":              ENTRYPOINT_TYPE_SQL_ACTION,
	"editor-intelligence":     ENTRYPOINT_TYPE_EDITOR_INTELLIGENCE,
	"ai-tool-provider":        ENTRYPOINT_TYPE_AI_TOOL_PROVIDER,
	"ui-skin":                 ENTRYPOINT_TYPE_UI_SKIN,
	"policy-enforcer":         ENTRYPOINT_TYPE_POLICY_ENFORCER,
	"log-sink":                ENTRYPOINT_TYPE_LOG_SINK,
}

// Permission_wire_name maps an enum value to its wire literal.
var Permission_wire_name = map[Permission]string{
	PERMISSION_NET_DB:         "net:db",
	PERMISSION_NET_MCP:        "net:mcp",
	PERMISSION_NET_GENERAL:    "net:general",
	PERMISSION_FS_READ_CONFIG: "fs:read-config",
	PERMISSION_FS_WRITE_DATA:  "fs:write-data",
	PERMISSION_PROCESS_SPAWN:  "process:spawn",
	PERMISSION_ENV_READ:       "env:read",
	PERMISSION_UI_CLIPBOARD:   "ui:clipboard",
	PERMISSION_UI_NOTIFY:      "ui:notify",
}

// Permission_value maps a wire literal to its enum value.
var Permission_value = map[string]Permission{
	"net:db":         PERMISSION_NET_DB,
	"net:mcp":        PERMISSION_NET_MCP,
	"net:general":    PERMISSION_NET_GENERAL,
	"fs:read-config": PERMISSION_FS_READ_CONFIG,
	"fs:write-data":  PERMISSION_FS_WRITE_DATA,
	"process:spawn":  PERMISSION_PROCESS_SPAWN,
	"env:read":       PERMISSION_ENV_READ,
	"ui:clipboard":   PERMISSION_UI_CLIPBOARD,
	"ui:notify":      PERMISSION_UI_NOTIFY,
}

// DataPolicy_wire_name maps an enum value to its wire literal.
var DataPolicy_wire_name = map[DataPolicy]string{
	DATA_POLICY_EXPORT_THEN_PRESERVE: "export-then-preserve",
	DATA_POLICY_EXPORT_THEN_DELETE:   "export-then-delete",
	DATA_POLICY_NO_USER_DATA:         "no-user-data",
}

// DataPolicy_value maps a wire literal to its enum value.
var DataPolicy_value = map[string]DataPolicy{
	"export-then-preserve": DATA_POLICY_EXPORT_THEN_PRESERVE,
	"export-then-delete":   DATA_POLICY_EXPORT_THEN_DELETE,
	"no-user-data":         DATA_POLICY_NO_USER_DATA,
}

type AdviceEvidence struct {
	Source string `json:"source"`
	Field  string `json:"field"`
	Detail string `json:"detail"`
}

type Advice struct {
	AdviceId        string           `json:"advice_id"`
	Kind            AdviceKind       `json:"kind"`
	Intent          AdviceIntent     `json:"intent"`
	Summary         string           `json:"summary"`
	Rationale       string           `json:"rationale"`
	Confidence      float64          `json:"confidence"`
	Evidence        []AdviceEvidence `json:"evidence"`
	ExpiresAt       string           `json:"expires_at"`
	MaskingPolicyId string           `json:"masking_policy_id"`
	SuggestedSql    string           `json:"suggested_sql"`
	ExecutionMode   ExecutionMode    `json:"execution_mode"`
}

type AdviceRequest struct {
	SessionId     string        `json:"session_id"`
	Kinds         []AdviceKind  `json:"kinds"`
	Sql           string        `json:"sql"`
	ProfileId     string        `json:"profile_id"`
	ExecutionMode ExecutionMode `json:"execution_mode"`
	MaxResults    int32         `json:"max_results"`
}

type AdviceResponse struct {
	Advices    []Advice `json:"advices"`
	Executable bool     `json:"executable"`
	Note       string   `json:"note"`
}

type AdviceSafetyCheck struct {
	CheckId    string `json:"check_id"`
	Executable bool   `json:"executable"`
	AllSuggest bool   `json:"all_suggest"`
	Compliant  bool   `json:"compliant"`
}

type ConfirmCredential struct {
	CredentialId string `json:"credential_id"`
	IssuedAt     string `json:"issued_at"`
	ExpireAt     string `json:"expire_at"`
	Source       string `json:"source"`
}

type AdviceAudit struct {
	AdviceId   string `json:"advice_id"`
	ExecutedAt string `json:"executed_at"`
	Executor   string `json:"executor"`
	Executed   bool   `json:"executed"`
	Result     string `json:"result"`
	WasConfirm bool   `json:"was_confirm"`
}

type AdviceExecutionCheck struct {
	CheckId                     string `json:"check_id"`
	Executable                  bool   `json:"executable"`
	AllSuggest                  bool   `json:"all_suggest"`
	NoBatchAuthorized           bool   `json:"no_batch_authorized"`
	CredentialOnlyWhenConfirmed bool   `json:"credential_only_when_confirmed"`
	Compliant                   bool   `json:"compliant"`
}

type SignatureEnvelope struct {
	PayloadType    string             `json:"payload_type"`
	Payload        string             `json:"payload"`
	Signature      string             `json:"signature"`
	KeyId          string             `json:"key_id"`
	Algorithm      SignatureAlgorithm `json:"algorithm"`
	ArtifactDigest string             `json:"artifact_digest"`
}

type SBOMReference struct {
	Format string `json:"format"`
	Uri    string `json:"uri"`
	Digest string `json:"digest"`
}

type ProvenanceAssertion struct {
	BuilderId        string   `json:"builder_id"`
	SourceRepository string   `json:"source_repository"`
	SourceRef        string   `json:"source_ref"`
	BuildInvocation  string   `json:"build_invocation"`
	MaterialDigests  []string `json:"material_digests"`
}

type AttestationBundle struct {
	ArtifactName    string              `json:"artifact_name"`
	ArtifactVersion string              `json:"artifact_version"`
	Signature       SignatureEnvelope   `json:"signature"`
	Sbom            SBOMReference       `json:"sbom"`
	Provenance      ProvenanceAssertion `json:"provenance"`
	DirectoryDigest string              `json:"directory_digest"`
	Status          VerificationStatus  `json:"status"`
}

type ProbeCapabilitiesRequest struct {
	Kind DatabaseKind `json:"kind"`
}

type ProbeCapabilitiesResponse struct {
	Kind      DatabaseKind `json:"kind"`
	Supported []Capability `json:"supported"`
}

type Error struct {
	Code         Code   `json:"code"`
	Message      string `json:"message"`
	FallbackHint string `json:"fallback_hint"`
}

type CatalogNode struct {
	Name          string        `json:"name"`
	Type          NodeType      `json:"type"`
	QualifiedName string        `json:"qualified_name"`
	Comment       string        `json:"comment"`
	Children      []CatalogNode `json:"children"`
}

type CatalogSnapshot struct {
	Id             string                `json:"id"`
	CapturedAtUnix int64                 `json:"captured_at_unix"`
	Roots          []CatalogNode         `json:"roots"`
	ColumnKeys     map[string]ColumnKeys `json:"column_keys"`
	Names          []string              `json:"names"`
}

type ColumnKeys struct {
	Names []string `json:"names"`
}

type ListSchemasRequest struct {
	SessionId string `json:"session_id"`
}

type ListTablesRequest struct {
	SessionId string `json:"session_id"`
	Database  string `json:"database"`
	Schema    string `json:"schema"`
}

type ListColumnsRequest struct {
	SessionId string `json:"session_id"`
	Database  string `json:"database"`
	Schema    string `json:"schema"`
	Table     string `json:"table"`
}

type DiffRequest struct {
	LeftSnapshotId  string `json:"left_snapshot_id"`
	RightSnapshotId string `json:"right_snapshot_id"`
}

type DiffResponse struct {
	Statements []string `json:"statements"`
}

type ColumnSummary struct {
	Name       string `json:"name"`
	TypeName   string `json:"type_name"`
	Nullable   bool   `json:"nullable"`
	PrimaryKey bool   `json:"primary_key"`
	Comment    string `json:"comment"`
}

type ForeignKeySummary struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
}

type TableSummary struct {
	Name             string              `json:"name"`
	Schema           string              `json:"schema"`
	Columns          []ColumnSummary     `json:"columns"`
	ForeignKeys      []ForeignKeySummary `json:"foreign_keys"`
	Priority         TablePriority       `json:"priority"`
	TruncatedColumns uint32              `json:"truncated_columns"`
}

type SampleConstraint struct {
	MaxRows      uint32 `json:"max_rows"`
	MaxCellBytes uint32 `json:"max_cell_bytes"`
}

type ContextRequest struct {
	ConnectionId      string                   `json:"connection_id"`
	Schema            string                   `json:"schema"`
	Tables            []string                 `json:"tables"`
	TokenBudget       uint32                   `json:"token_budget"`
	IncludeComments   bool                     `json:"include_comments"`
	Sample            SampleConstraint         `json:"sample"`
	PriorityOverrides map[string]TablePriority `json:"priority_overrides"`
}

type Truncation struct {
	Reason   TruncationReason `json:"reason"`
	Detail   string           `json:"detail"`
	Affected []string         `json:"affected"`
}

type ContextPack struct {
	Tables            []TableSummary `json:"tables"`
	EstimatedTokens   uint32         `json:"estimated_tokens"`
	Truncations       []Truncation   `json:"truncations"`
	SchemaFingerprint string         `json:"schema_fingerprint"`
}

type BuildContextRequest struct {
	Request ContextRequest `json:"request"`
}

type BuildContextResponse struct {
	Pack  ContextPack `json:"pack"`
	Error Error       `json:"error"`
}

type DeprecationInfo struct {
	Contract      string          `json:"contract"`
	Phase         RetirementPhase `json:"phase"`
	DeprecatedIn  string          `json:"deprecated_in"`
	SunsetVersion string          `json:"sunset_version"`
	Successor     string          `json:"successor"`
	Reason        string          `json:"reason"`
	Migration     string          `json:"migration"`
	Consumers     []string        `json:"consumers"`
}

type RetirementReport struct {
	Entries    []DeprecationInfo `json:"entries"`
	Compliant  bool              `json:"compliant"`
	Violations []string          `json:"violations"`
}

type LicenseSpec struct {
	Kind           LicenseKind `json:"kind"`
	SpdxExpression string      `json:"spdx_expression"`
	CommercialSku  string      `json:"commercial_sku"`
	SeatLimit      int64       `json:"seat_limit"`
	TrialEndsAt    string      `json:"trial_ends_at"`
}

type LicenseCheckRequest struct {
	License    LicenseSpec       `json:"license"`
	Stage      LicenseCheckStage `json:"stage"`
	DeviceHash string            `json:"device_hash"`
}

type LicenseCheckResponse struct {
	Allowed     bool   `json:"allowed"`
	Reason      string `json:"reason"`
	GraceEndsAt string `json:"grace_ends_at"`
}

type MeteringEvent struct {
	PluginId   string `json:"plugin_id"`
	Version    string `json:"version"`
	Feature    string `json:"feature"`
	Count      uint64 `json:"count"`
	Period     string `json:"period"`
	DeviceHash string `json:"device_hash"`
}

type MeteringBatch struct {
	Events       []MeteringEvent `json:"events"`
	BatchId      string          `json:"batch_id"`
	AggregatedAt string          `json:"aggregated_at"`
}

type SettlementStatementRequest struct {
	PluginId string `json:"plugin_id"`
	Period   string `json:"period"`
	Cursor   string `json:"cursor"`
}

type SettlementLine struct {
	Feature     string `json:"feature"`
	Units       uint64 `json:"units"`
	AmountMinor string `json:"amount_minor"`
	Currency    string `json:"currency"`
}

type SettlementStatement struct {
	PluginId    string           `json:"plugin_id"`
	Period      string           `json:"period"`
	Lines       []SettlementLine `json:"lines"`
	TotalMinor  string           `json:"total_minor"`
	Currency    string           `json:"currency"`
	ExternalRef string           `json:"external_ref"`
}

type SettlementRequest struct {
	PluginId       string `json:"plugin_id"`
	Period         string `json:"period"`
	IdempotencyKey string `json:"idempotency_key"`
}

type SettlementResponse struct {
	Status      SettlementStatus `json:"status"`
	ExternalRef string           `json:"external_ref"`
	SettledAt   string           `json:"settled_at"`
}

type RegionRoute struct {
	RegionCode       string       `json:"region_code"`
	SettlementEntity string       `json:"settlement_entity"`
	DeliveryMode     DeliveryMode `json:"delivery_mode"`
}

type TaxProfile struct {
	RegionCode string  `json:"region_code"`
	TaxId      string  `json:"tax_id"`
	TaxRate    float64 `json:"tax_rate"`
	TaxKind    string  `json:"tax_kind"`
}

type InvoiceRef struct {
	InvoiceId   string   `json:"invoice_id"`
	Currency    Currency `json:"currency"`
	IssuedAt    string   `json:"issued_at"`
	DocumentUrl string   `json:"document_url"`
}

type SettlementRequestV11 struct {
	Base    SettlementRequest `json:"base"`
	Route   RegionRoute       `json:"route"`
	Tax     TaxProfile        `json:"tax"`
	Invoice InvoiceRef        `json:"invoice"`
}

type RegionComplianceCheck struct {
	RegionCode string      `json:"region_code"`
	Route      RegionRoute `json:"route"`
	Tax        TaxProfile  `json:"tax"`
	Consistent bool        `json:"consistent"`
}

type SettlementStatementRequestV1 struct {
	PluginId string `json:"plugin_id"`
	Period   string `json:"period"`
	Cursor   string `json:"cursor"`
	Sandbox  bool   `json:"sandbox"`
}

type SettlementStatementResponseV1 struct {
	Settlement  SettlementStatementRequestV1 `json:"settlement"`
	Status      SettlementStatus             `json:"status"`
	Lines       []SettlementLine             `json:"lines"`
	TotalMinor  string                       `json:"total_minor"`
	Currency    string                       `json:"currency"`
	ExternalRef string                       `json:"external_ref"`
	Mismatch    string                       `json:"mismatch"`
}

type SettlementRequestV1 struct {
	Base           SettlementRequest `json:"base"`
	Route          RegionRoute       `json:"route"`
	Tax            TaxProfile        `json:"tax"`
	Invoice        InvoiceRef        `json:"invoice"`
	Sandbox        bool              `json:"sandbox"`
	IdempotencyKey string            `json:"idempotency_key"`
}

type SettlementRefundRequest struct {
	Base          SettlementRequest `json:"base"`
	DisputeReason string            `json:"dispute_reason"`
	ExternalRef   string            `json:"external_ref"`
}

type SettlementRefundResponse struct {
	Status             SettlementStatus `json:"status"`
	ExternalRef        string           `json:"external_ref"`
	SettledAt          string           `json:"settled_at"`
	ResolvedByExternal bool             `json:"resolved_by_external"`
}

type ReconcileRequest struct {
	PluginId    string `json:"plugin_id"`
	Period      string `json:"period"`
	ExternalRef string `json:"external_ref"`
	Sandbox     bool   `json:"sandbox"`
}

type ReconcileResponse struct {
	Consistent         bool   `json:"consistent"`
	MismatchedFeatures string `json:"mismatched_features"`
	Reason             string `json:"reason"`
}

type EmbeddedAbiHeader struct {
	AbiVersion         uint32 `json:"abi_version"`
	MinAbiVersion      uint32 `json:"min_abi_version"`
	TargetTriple       string `json:"target_triple"`
	CapabilityRevision string `json:"capability_revision"`
}

type EmbeddedExport struct {
	Symbol     string `json:"symbol"`
	Capability string `json:"capability"`
	Signature  string `json:"signature"`
	Pure       bool   `json:"pure"`
}

type EmbeddedMemoryContract struct {
	Ownership        string `json:"ownership"`
	Encoding         string `json:"encoding"`
	MaxRequestBytes  uint32 `json:"max_request_bytes"`
	MaxResponseBytes uint32 `json:"max_response_bytes"`
}

type EmbeddedAbiDescriptor struct {
	Header  EmbeddedAbiHeader      `json:"header"`
	Exports []EmbeddedExport       `json:"exports"`
	Memory  EmbeddedMemoryContract `json:"memory"`
}

type HostConstraint struct {
	VersionRange string            `json:"version_range"`
	Protocol     ExtensionProtocol `json:"protocol"`
}

type Entrypoint struct {
	Type EntrypointType `json:"type"`
	Id   string         `json:"id"`
	Impl string         `json:"impl"`
}

type ExtensionRequires struct {
	Id       string `json:"id"`
	Version  string `json:"version"`
	Optional bool   `json:"optional"`
}

type UninstallPolicy struct {
	DataPolicy                 DataPolicy `json:"data_policy"`
	RequiresNoActiveConnection bool       `json:"requires_no_active_connection"`
}

type ExtensionMetadata struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Vendor      string `json:"vendor"`
	License     string `json:"license"`
	Description string `json:"description"`
}

type ExtensionSpec struct {
	Host        HostConstraint      `json:"host"`
	Runtime     ExtensionRuntime    `json:"runtime"`
	Entrypoints []Entrypoint        `json:"entrypoints"`
	Permissions []Permission        `json:"permissions"`
	Requires    []ExtensionRequires `json:"requires"`
	Uninstall   UninstallPolicy     `json:"uninstall"`
}

type ExtensionManifest struct {
	ApiVersion string            `json:"api_version"`
	Kind       ExtensionKind     `json:"kind"`
	Metadata   ExtensionMetadata `json:"metadata"`
	Spec       ExtensionSpec     `json:"spec"`
}

type Column struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Nullable     bool   `json:"nullable"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	Comment      string `json:"comment"`
}

type Row struct {
	Values []Value `json:"values"`
}

type Value struct {
	NullValue        string  `json:"null_value"`
	StringValue      string  `json:"string_value"`
	IntValue         int64   `json:"int_value"`
	UintValue        uint64  `json:"uint_value"`
	DoubleValue      float64 `json:"double_value"`
	BoolValue        bool    `json:"bool_value"`
	BytesValue       []byte  `json:"bytes_value"`
	ValueNullValue   string  `json:"Value_null_value,omitempty"`
	ValueStringValue string  `json:"Value_string_value,omitempty"`
	ValueIntValue    int64   `json:"Value_int_value,omitempty"`
	ValueUintValue   uint64  `json:"Value_uint_value,omitempty"`
	ValueDoubleValue float64 `json:"Value_double_value,omitempty"`
	ValueBoolValue   bool    `json:"Value_bool_value,omitempty"`
	ValueBytesValue  []byte  `json:"Value_bytes_value,omitempty"`
}

type SeekKey struct {
	Name       string  `json:"name"`
	Kind       KeyKind `json:"kind"`
	Descending bool    `json:"descending"`
}

type Page struct {
	Columns     []Column `json:"columns"`
	Rows        []Row    `json:"rows"`
	StartCursor []string `json:"start_cursor"`
	EndCursor   []string `json:"end_cursor"`
	HasMore     bool     `json:"has_more"`
}

type QueryPageRequest struct {
	SessionId  string   `json:"session_id"`
	Database   string   `json:"database"`
	Sql        string   `json:"sql"`
	Limit      int32    `json:"limit"`
	Cursor     []string `json:"cursor"`
	Backward   bool     `json:"backward"`
	KeyColumns []Column `json:"key_columns"`
}

type ToolDescriptor struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	InputSchema     []byte `json:"input_schema"`
	OutputSchema    []byte `json:"output_schema"`
	RequiresConfirm bool   `json:"requires_confirm"`
}

type ToolCall struct {
	Name         string `json:"name"`
	Arguments    []byte `json:"arguments"`
	ConfirmToken string `json:"confirm_token"`
}

type ToolResult struct {
	IsError bool   `json:"is_error"`
	Content []byte `json:"content"`
}

type Risk struct {
	Level         Level    `json:"level"`
	Summary       string   `json:"summary"`
	Reasons       []string `json:"reasons"`
	UnboundedScan bool     `json:"unboundedScan"`
}

type SemanticColumn struct {
	Schema          string           `json:"schema"`
	Table           string           `json:"table"`
	Column          string           `json:"column"`
	Sensitivity     SensitivityLevel `json:"sensitivity"`
	MaskingPolicyId string           `json:"masking_policy_id"`
}

type SemanticProfile struct {
	ProfileId string           `json:"profile_id"`
	Version   int32            `json:"version"`
	Columns   []SemanticColumn `json:"columns"`
	Source    string           `json:"source"`
}

type SemanticMaskingCheck struct {
	ProfileId       string           `json:"profile_id"`
	MaskingPolicyId string           `json:"masking_policy_id"`
	Sensitivity     SensitivityLevel `json:"sensitivity"`
	Consistent      bool             `json:"consistent"`
}

type ConnectionSpec struct {
	Id          string            `json:"id"`
	Kind        DatabaseKind      `json:"kind"`
	Dsn         string            `json:"dsn"`
	DisplayName string            `json:"display_name"`
	Options     map[string]string `json:"options"`
}

type SessionHandle struct {
	Id           string `json:"id"`
	ConnectionId string `json:"connection_id"`
	Database     string `json:"database"`
	Schema       string `json:"schema"`
}

type OpenSessionRequest struct {
	Connection ConnectionSpec `json:"connection"`
	Database   string         `json:"database"`
	Schema     string         `json:"schema"`
}

type OpenSessionResponse struct {
	Session SessionHandle `json:"session"`
}

type CloseSessionRequest struct {
	SessionId string `json:"session_id"`
}

type CloseSessionResponse struct {
}
