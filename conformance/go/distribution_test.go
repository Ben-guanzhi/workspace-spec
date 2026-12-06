package conformance

// P5 分发链的共享用例执行器（T5.2 / T5.3）。
//
// extension-lifecycle.json 的 distribution 组里这两个用例一直标着
// runner=pending / owner=P5 —— 共享契约定义了它们，但没有任何地方执行。
// 这里把它们跑起来，验的是真实实现（host-sdk/signature、host-sdk/install），
// 而不是"应该如此"的描述。

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ben-guanzhi/host-sdk/install"
	"github.com/Ben-guanzhi/host-sdk/signature"
)

// distributionCases 只解析 distribution 组。
func distributionCases(t *testing.T) []struct {
	Name   string `json:"name"`
	Rule   string `json:"rule"`
	Input  map[string]any `json:"input"`
	Expect string `json:"expect"`
	Code   string `json:"code"`
} {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "extension-lifecycle.json"))
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var groups []struct {
		ID     string `json:"id"`
		Cases  []struct {
			Name   string         `json:"name"`
			Rule   string         `json:"rule"`
			Input  map[string]any `json:"input"`
			Expect string         `json:"expect"`
			Code   string         `json:"code"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &groups); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, g := range groups {
		if g.ID == "distribution" {
			out := make([]struct {
				Name   string         `json:"name"`
				Rule   string         `json:"rule"`
				Input  map[string]any `json:"input"`
				Expect string         `json:"expect"`
				Code   string         `json:"code"`
			}, 0, len(g.Cases))
			for _, c := range g.Cases {
				out = append(out, struct {
					Name   string         `json:"name"`
					Rule   string         `json:"rule"`
					Input  map[string]any `json:"input"`
					Expect string         `json:"expect"`
					Code   string         `json:"code"`
				}(c))
			}
			return out
		}
	}
	t.Fatal("distribution 组不存在")
	return nil
}

// signature-verify：签名覆盖的字节被改动即拒绝（ERR_SIGNATURE_INVALID）。
// 用例的输入故意给了一个全零摘要 + tampered=true —— 执行器把它翻译成真实攻击：
// 用可信 key 签一个包，再改一个字节。
func TestDistributionSignatureVerify(t *testing.T) {
	found := false
	for _, tc := range distributionCases(t) {
		if tc.Name != "signature-verify" {
			continue
		}
		found = true
		if tc.Expect != "reject" {
			t.Fatalf("用例期望 = %s", tc.Expect)
		}
		seed, pub, err := signature.GenerateKey()
		if err != nil {
			t.Fatal(err)
		}
		signer, err := signature.NewSigner("publisher-a", seed)
		if err != nil {
			t.Fatal(err)
		}
		allow, err := signature.NewAllowList([]signature.KeyEntry{{
			KeyID: "publisher-a", Algorithm: signature.AlgorithmEd25519,
			PublicKey: base64.StdEncoding.EncodeToString(pub),
		}})
		if err != nil {
			t.Fatal(err)
		}
		artifact := []byte("shipped plugin bytes")
		env := signer.Sign(artifact, []byte(`{"builder":"ci"}`))

		tampered, _ := tc.Input["tampered"].(bool)
		got := artifact
		if tampered {
			got = append([]byte(nil), artifact...)
			got[0] ^= 0x01
		}
		err = signature.Verify(allow, env, got)
		if tampered {
			if !errors.Is(err, signature.ErrDigestMismatch) && !errors.Is(err, signature.ErrSignatureInvalid) {
				t.Errorf("篡改后期望拒绝（签名/摘要类错误），得到 %v", err)
			}
			var code string
			switch {
			case errors.Is(err, signature.ErrSignatureInvalid):
				code = "ERR_SIGNATURE_INVALID"
			case errors.Is(err, signature.ErrDigestMismatch):
				code = "ERR_DIGEST_MISMATCH"
			}
			if code != tc.Code {
				t.Errorf("错误码 = %s, 用例要求 %s", code, tc.Code)
			}
			return
		}
		if err != nil {
			t.Errorf("未篡改却被拒: %v", err)
		}
	}
	if !found {
		t.Skip("distribution 组里没有 signature-verify")
	}
}

// upgrade-rollback：升级中途失败时回滚到上一版本，状态与数据一致。
// 用例的输入是 from=1.2.0 / to=1.3.0 / failAt=install / stateBefore=enabled，
// 期望 rollback + versionAfter=1.2.0。
func TestDistributionUpgradeRollback(t *testing.T) {
	for _, tc := range distributionCases(t) {
		if tc.Name != "upgrade-rollback" {
			continue
		}
		root := t.TempDir()
		inst := &install.Installer{Root: root}
		ctx := context.Background()

		from, _ := tc.Input["from"].(string)
		to, _ := tc.Input["to"].(string)
		if err := inst.Install(ctx, install.Artifact{ID: "a", Version: from, Payload: []byte(from)}); err != nil {
			t.Fatalf("装基线版本: %v", err)
		}
		failAt, _ := tc.Input["failAt"].(string)
		inst.Fault = &install.Fault{At: failAt, Err: errors.New("injected install failure")}
		if err := inst.Install(ctx, install.Artifact{ID: "a", Version: to, Payload: []byte(to)}); err == nil {
			t.Fatal("注入的失败没有让安装失败")
		}
		inst.Fault = nil
		if err := inst.Rollback(ctx, "a"); err != nil {
			t.Fatalf("回滚: %v", err)
		}
		st, err := inst.Current("a")
		if err != nil {
			t.Fatalf("回滚后状态不可读: %v", err)
		}
		if st.Version != from {
			t.Errorf("回滚后版本 = %s, 用例要求 %s", st.Version, tc.Input["versionAfter"])
		}
		// 状态一致 = 文件内容也回到上一版，不只是状态字段。
		raw, err := os.ReadFile(filepath.Join(root, st.File))
		if err != nil {
			t.Fatalf("读回滚后的文件: %v", err)
		}
		if string(raw) != from {
			t.Errorf("文件内容 = %q, 状态说版本是 %s", raw, from)
		}
		return
	}
	t.Skip("distribution 组里没有 upgrade-rollback")
}
