// Code generated from workspace-spec @ dc94cc915e10babc5e6dcd4533615b2f8ad11ad6. DO NOT EDIT.
package spec

type AdviceKind int32

const (
	ADVICE_KIND_UNSPECIFIED = 0
	ADVICE_KIND_QUERY       = 1
	ADVICE_KIND_MASK        = 2
	ADVICE_KIND_INDEX       = 3
)

type AdviceIntent int32

const (
	ADVICE_INTENT_UNSPECIFIED = 0
	ADVICE_INTENT_SUGGEST     = 1
)

type ExecutionMode int32

const (
	ADVICE_EXECUTION_SUGGEST = 0
	ADVICE_EXECUTION_CONFIRM = 1
)

type SignatureAlgorithm int32

const (
	SIGNATURE_ALGORITHM_UNSPECIFIED       = 0
	SIGNATURE_ALGORITHM_COSIGN_ECDSA_P256 = 1
	SIGNATURE_ALGORITHM_COSIGN_RSA_PSS    = 2
	SIGNATURE_ALGORITHM_IN_TOTO_DSSE      = 3
)

type VerificationStatus int32

const (
	VERIFICATION_STATUS_UNSPECIFIED = 0
	VERIFICATION_STATUS_VERIFIED    = 1
	VERIFICATION_STATUS_UNSIGNED    = 2
	VERIFICATION_STATUS_INVALID     = 3
	VERIFICATION_STATUS_UNVERIFIED  = 4
)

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

type Code int32

const (
	CODE_UNSPECIFIED      = 0
	CODE_NOT_SUPPORTED    = 1
	CODE_INVALID_ARGUMENT = 2
	CODE_CONNECTION       = 3
	CODE_RISK_REJECTED    = 4
	CODE_INTERNAL         = 5
)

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

type TablePriority int32

const (
	TABLE_PRIORITY_UNSPECIFIED = 0
	TABLE_PRIORITY_CORE        = 1
	TABLE_PRIORITY_NORMAL      = 2
	TABLE_PRIORITY_AUXILIARY   = 3
)

type TruncationReason int32

const (
	TRUNCATION_REASON_UNSPECIFIED  = 0
	TRUNCATION_REASON_TABLES       = 1
	TRUNCATION_REASON_COLUMNS      = 2
	TRUNCATION_REASON_COMMENTS     = 3
	TRUNCATION_REASON_FOREIGN_KEYS = 4
)

type RetirementPhase int32

const (
	RETIREMENT_PHASE_UNSPECIFIED = 0
	RETIREMENT_PHASE_ACTIVE      = 1
	RETIREMENT_PHASE_DEPRECATED  = 2
	RETIREMENT_PHASE_SUNSET      = 3
	RETIREMENT_PHASE_RETIRED     = 4
)

type LicenseKind int32

const (
	LICENSE_KIND_UNSPECIFIED = 0
	LICENSE_KIND_PER_SEAT    = 1
	LICENSE_KIND_SITE        = 2
	LICENSE_KIND_OEM         = 3
	LICENSE_KIND_TRIAL       = 4
)

type LicenseCheckStage int32

const (
	LICENSE_CHECK_STAGE_UNSPECIFIED = 0
	LICENSE_CHECK_STAGE_INSTALL     = 1
	LICENSE_CHECK_STAGE_RUNTIME     = 2
	LICENSE_CHECK_STAGE_GRACE       = 3
)

type SettlementStatus int32

const (
	SETTLEMENT_STATUS_UNSPECIFIED = 0
	SETTLEMENT_STATUS_PENDING     = 1
	SETTLEMENT_STATUS_SETTLED     = 2
	SETTLEMENT_STATUS_DISPUTED    = 3
)

type Currency int32

const (
	CURRENCY_UNSPECIFIED = 0
	CURRENCY_CNY         = 1
	CURRENCY_USD         = 2
	CURRENCY_EUR         = 3
	CURRENCY_JPY         = 4
	CURRENCY_GBP         = 5
)

type DeliveryMode int32

const (
	DELIVERY_MODE_UNSPECIFIED = 0
	DELIVERY_MODE_ELECTRONIC  = 1
	DELIVERY_MODE_PAPER       = 2
	DELIVERY_MODE_NONE        = 3
)

type EmbeddedTarget int32

const (
	EMBEDDED_TARGET_UNSPECIFIED = 0
	EMBEDDED_TARGET_IN_TREE     = 1
	EMBEDDED_TARGET_SIDECAR     = 2
	EMBEDDED_TARGET_CGO         = 3
	EMBEDDED_TARGET_WASM        = 4
)

type EmbeddedAbiError int32

const (
	EMBEDDED_ERR_UNSPECIFIED         = 0
	EMBEDDED_ERR_ABI_MISMATCH        = 1
	EMBEDDED_ERR_UNKNOWN_SYMBOL      = 2
	EMBEDDED_ERR_TOO_LARGE           = 3
	EMBEDDED_ERR_CAPABILITY_NOT_PURE = 4
	EMBEDDED_ERR_INTERNAL            = 5
)

type ExtensionKind int32

const (
	EXTENSION_KIND_UNSPECIFIED = 0
	EXTENSION_KIND_EXTENSION   = 1
	EXTENSION_KIND_PLUGIN      = 2
	EXTENSION_KIND_TOOL        = 3
)

type ExtensionRuntime int32

const (
	EXTENSION_RUNTIME_UNSPECIFIED = 0
	EXTENSION_RUNTIME_INPROC      = 1
	EXTENSION_RUNTIME_WASM        = 2
	EXTENSION_RUNTIME_PROCESS     = 3
)

type ExtensionProtocol int32

const (
	EXTENSION_PROTOCOL_UNSPECIFIED = 0
	EXTENSION_PROTOCOL_PLUGIN_V2   = 1
	EXTENSION_PROTOCOL_PLUGIN_V3   = 2
	EXTENSION_PROTOCOL_MCP         = 3
	EXTENSION_PROTOCOL_LSP         = 4
	EXTENSION_PROTOCOL_HTTP_JSON   = 5
)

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
)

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

type DataPolicy int32

const (
	DATA_POLICY_UNSPECIFIED          = 0
	DATA_POLICY_EXPORT_THEN_PRESERVE = 1
	DATA_POLICY_EXPORT_THEN_DELETE   = 2
	DATA_POLICY_NO_USER_DATA         = 3
)

type KeyKind int32

const (
	KEY_KIND_NOT_SEEKABLE = 0
	KEY_KIND_INTEGER      = 1
	KEY_KIND_TEXT         = 2
)

type Level int32

const (
	LEVEL_READ        = 0
	LEVEL_WRITE       = 1
	LEVEL_DESTRUCTIVE = 2
)

type SensitivityLevel int32

const (
	SENSITIVITY_LEVEL_UNSPECIFIED  = 0
	SENSITIVITY_LEVEL_PUBLIC       = 1
	SENSITIVITY_LEVEL_INTERNAL     = 2
	SENSITIVITY_LEVEL_CONFIDENTIAL = 3
	SENSITIVITY_LEVEL_RESTRICTED   = 4
)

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
