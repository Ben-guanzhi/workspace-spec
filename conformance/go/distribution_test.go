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
	Name   string         `json:"name"`
	Rule   string         `json:"rule"`
	Input  map[string]any `json:"input"`
	Expect string         `json:"expect"`
	Code   string         `json:"code"`
} {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "extension-lifecycle.json"))
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var doc struct {
		Groups []struct {
			ID    string `json:"id"`
			Cases []struct {
				Name   string         `json:"name"`
				Rule   string         `json:"rule"`
				Input  map[string]any `json:"input"`
				Expect string         `json:"expect"`
				Code   string         `json:"code"`
			} `json:"cases"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, g := range doc.Groups {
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
		if !tampered {
			if err := signature.Verify(allow, env, artifact); err != nil {
				t.Errorf("未篡改却被拒: %v", err)
			}
			return
		}
		// 用例的规则是「签名覆盖的字节被改动即拒绝」，代码 ERR_SIGNATURE_INVALID。
		// 签名覆盖 digest + payload，所以改 payload（而不是产物字节）才落在
		// 「签名不覆盖」这条路径上；改产物字节会先被摘要不符挡住，那是另一条
		// 同样正确的拒绝路径（ERR_DIGEST_MISMATCH），下面单独断言。
		tamperedEnv := env
		tamperedEnv.Payload = base64.StdEncoding.EncodeToString([]byte(`{"builder":"evil"}`))
		err = signature.Verify(allow, tamperedEnv, artifact)
		if !errors.Is(err, signature.ErrSignatureInvalid) {
			t.Errorf("篡改签名覆盖的字节后得到 %v, 期望 ERR_SIGNATURE_INVALID", err)
		}
		if code := errorCode(err); code != tc.Code {
			t.Errorf("错误码 = %s, 用例要求 %s", code, tc.Code)
		}
		// 产物字节被改：摘要不符，同样必须拒绝。
		got := append([]byte(nil), artifact...)
		got[0] ^= 0x01
		if err := signature.Verify(allow, env, got); !errors.Is(err, signature.ErrDigestMismatch) {
			t.Errorf("产物被篡改后得到 %v, 期望 ERR_DIGEST_MISMATCH", err)
		}
	}
	if !found {
		t.Skip("distribution 组里没有 signature-verify")
	}
}

// errorCode 把校验错误翻译成用例里的错误码字面量。
func errorCode(err error) string {
	switch {
	case errors.Is(err, signature.ErrSignatureInvalid):
		return "ERR_SIGNATURE_INVALID"
	case errors.Is(err, signature.ErrDigestMismatch):
		return "ERR_DIGEST_MISMATCH"
	case errors.Is(err, signature.ErrUnknownKey):
		return "ERR_UNKNOWN_KEY"
	case errors.Is(err, signature.ErrUnsupportedAlgorithm):
		return "ERR_UNSUPPORTED_ALGORITHM"
	}
	return ""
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
		// 用例的 failAt 是面向行为的（"install" 阶段失败），安装器的注入点
		// 是面向机制的（stage/backup/replace）。映射关系写在这里，避免用例
		// 被某一个实现的内部步骤名绑住。
		at := map[string]string{"install": "replace", "stage": "stage", "backup": "backup", "replace": "replace"}[failAt]
		if at == "" {
			at = failAt
		}
		inst.Fault = &install.Fault{At: at, Err: errors.New("injected install failure")}
		if err := inst.Install(ctx, install.Artifact{ID: "a", Version: to, Payload: []byte(to)}); err == nil {
			t.Fatal("注入的失败没有让安装失败")
		}
		inst.Fault = nil
		// 失败路径自己把备份搬回去：安装中止后版本与文件都回到上一版。
		assertVersionAndFile(t, root, inst, "a", from, tc.Input["versionAfter"])

		// 显式回滚是另一件事：一次**成功**的升级之后，用户要退回上一版。
		// （失败的升级不留快照 —— 它根本没成功过，回滚的目标就是它自己恢复的
		// 那个版本。）
		if err := inst.Install(ctx, install.Artifact{ID: "a", Version: to, Payload: []byte(to)}); err != nil {
			t.Fatalf("装新版本: %v", err)
		}
		if err := inst.Rollback(ctx, "a"); err != nil {
			t.Fatalf("回滚: %v", err)
		}
		assertVersionAndFile(t, root, inst, "a", from, tc.Input["versionAfter"])
		return
	}
	t.Skip("distribution 组里没有 upgrade-rollback")
}

// assertVersionAndFile 断言「状态说的版本 == 文件内容 == 期望版本」，
// 三者一致才算状态一致。
func assertVersionAndFile(t *testing.T, root string, inst *install.Installer, id string, want, wantField any) {
	t.Helper()
	st, err := inst.Current(id)
	if err != nil {
		t.Fatalf("状态不可读: %v", err)
	}
	if st.Version != want {
		t.Errorf("版本 = %s, 期望 %s", st.Version, want)
	}
	if s, ok := wantField.(string); ok && st.Version != s {
		t.Errorf("版本 = %s, 用例要求 %s", st.Version, s)
	}
	raw, err := os.ReadFile(filepath.Join(root, st.File))
	if err != nil {
		t.Fatalf("读文件: %v", err)
	}
	if string(raw) != want {
		t.Errorf("文件内容 = %q, 状态说版本是 %s", raw, want)
	}
}
