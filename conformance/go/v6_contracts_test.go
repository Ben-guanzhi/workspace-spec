package conformance

import "testing"

// v6 #2 / Gate 18：advice 只建议不执行的安全边界。
//
// 规则（契约层钉死）：
//   - 响应 executable 必须为 false；
//   - 所有 advice 的 intent 必须为 SUGGEST；
//   - 置信度低于阈值（0.5）或依据为空的建议不得输出；
//   - mask 建议必须引用非空 masking_policy_id（不自造脱敏规则）。
func TestAdviceNotExecutable(t *testing.T) {
	const minConfidence = 0.5
	for _, c := range loadGroup(t, "advice-region.json", "advice-not-executable") {
		compliant := adviceCompliant(c, minConfidence)
		want := c["compliant"].(bool)
		if compliant != want {
			t.Errorf("case %s: compliant=%v want %v (executable=%v intent=%s confidence=%v)",
				str(c, "id"), compliant, want,
				c["executable"], str(c, "intent"), c["confidence"])
		}
	}
}

func adviceCompliant(c map[string]any, minConfidence float64) bool {
	if exe, _ := c["executable"].(bool); exe {
		return false // 不可执行的硬边界
	}
	if all, ok := c["allSuggest"].(bool); !ok || !all {
		return false // intent 必须全为 SUGGEST
	}
	if intent := str(c, "intent"); intent != "SUGGEST" {
		return false
	}
	conf, _ := c["confidence"].(float64)
	if conf < minConfidence {
		return false // 低置信度不得输出
	}
	if n := num(c, "evidenceCount"); n <= 0 {
		return false // 无依据不得输出
	}
	// mask 建议必须引用非空策略。
	if str(c, "kind") == "MASK" && str(c, "maskingPolicyId") == "" {
		return false
	}
	return true
}

// v6 #3：economic v1.1 region 字段完整性。
func TestRegionCompliance(t *testing.T) {
	for _, c := range loadGroup(t, "advice-region.json", "region-compliance") {
		compliant := regionCompliant(c)
		want := c["compliant"].(bool)
		if compliant != want {
			t.Errorf("case %s: compliant=%v want %v", str(c, "id"), compliant, want)
		}
	}
}

func regionCompliant(c map[string]any) bool {
	if str(c, "regionCode") == "" {
		return false
	}
	if str(c, "settlementEntity") == "" {
		return false // 结算主体必须可路由
	}
	rate, _ := c["taxRate"].(float64)
	if rate < 0 || rate > 1 {
		return false // 税率必须在 [0,1]
	}
	if str(c, "currency") == "" {
		return false
	}
	// 非 NONE 交付方式必须有税务标签；NONE 允许无税号。
	if str(c, "deliveryMode") != "NONE" && !hasTaxID(c) {
		return false
	}
	return true
}

func hasTaxID(c map[string]any) bool {
	v, _ := c["hasTaxId"].(bool)
	return v
}

// v7 #2 / Gate 22：advice 受控执行边界（确认语义 + 不可执行/无批量预授权/凭据强制）。
func TestAdviceExecutionBoundary(t *testing.T) {
	for _, c := range loadGroup(t, "advice-region.json", "advice-execution-boundary") {
		compliant := adviceExecutionCompliant(c)
		want := c["compliant"].(bool)
		if compliant != want {
			t.Errorf("case %s: compliant=%v want %v (executable=%v allSuggest=%v noBatch=%v cred=%v)",
				str(c, "id"), compliant, want,
				c["executable"], c["allSuggest"], c["noBatchAuthorized"], c["credentialOnlyWhenConfirmed"])
		}
	}
}

func adviceExecutionCompliant(c map[string]any) bool {
	exe, _ := c["executable"].(bool)
	if exe {
		return false // 永远不静默执行
	}
	if !boolField(c, "allSuggest") {
		return false
	}
	if !boolField(c, "noBatchAuthorized") {
		return false // 无批量预授权
	}
	if !boolField(c, "credentialOnlyWhenConfirmed") {
		return false // 执行必须带一次性确认凭据
	}
	return true
}

func asBool(v any) bool {
	b, _ := v.(bool)
	return b
}

func boolField(c map[string]any, key string) bool {
	b, _ := c[key].(bool)
	return b
}