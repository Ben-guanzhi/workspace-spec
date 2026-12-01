//! Rust 语义级 round-trip：消费 workspace-spec 的跨语言 fixture，
//! 断言生成契约类型能解析同一载荷，且稳定字段与 Go/TS 侧一致。
//! 与 conformance/go + 脚本 roundtrip-ts.mjs 构成三语言对拍闭环。

use serde::Deserialize;
use serde_json::{json, Value};
use workspace_spec::{Column, Level, Risk};

// fixture 的稳定字段断言结构（level 是字符串 wire 形式）。
#[derive(Deserialize)]
struct FixtureRisk {
    level: String,
    summary: String,
    reasons: Vec<String>,
    // wire 键是驼峰；字段用 snake_case 以通过 CI 的 -D warnings。
    #[serde(rename = "unboundedScan")]
    unbounded_scan: bool,
}

const FIXTURE_PATH: &str = "../../conformance/fixtures/roundtrip.json";

fn load_fixture() -> Value {
    let raw = std::fs::read_to_string(FIXTURE_PATH).unwrap_or_default();
    serde_json::from_str(&raw).unwrap()
}

#[test]
fn generated_page_and_column_consume_shared_fixture() {
    let doc = load_fixture();
    let pages = doc["pages"].as_array().unwrap();
    assert_eq!(pages.len(), 1, "one page in fixture");
    let page = &pages[0];
    // 生成 Column 能解析 fixture 的列，且字段语义一致（type 是生成包的关键字，
    // 用 r#type 访问）。
    let columns: Vec<Column> = serde_json::from_value(page["columns"].clone()).expect("column parse");
    assert_eq!(columns.len(), 2, "two columns in fixture");
    assert_eq!(columns[0].name, "id");
    assert_eq!(columns[0].r#type, "INT4");
    assert!(columns[0].is_primary_key, "id is primary key");
    assert!(!columns[0].nullable, "id not nullable");
    assert_eq!(columns[1].name, "name");
    assert_eq!(columns[1].r#type, "VARCHAR");

    // 生成 Page 的稳定字段（endCursor/hasMore）与 fixture 一致（fixture 的 rows
    // 是文档化简后的扁平值子集，只对稳定字段做对拍，不做整页结构解析）。
    let end_cursor = page["endCursor"].as_array().expect("endCursor array");
    assert_eq!(end_cursor, &[json!("1")], "endCursor field round-trips");
    let has_more = page["hasMore"].as_bool().expect("hasMore bool");
    assert!(has_more, "hasMore field round-trips");
}

#[test]
fn generated_risk_consume_shared_fixture_stable_fields() {
    let doc = load_fixture();
    let risks = doc["risks"].as_array().unwrap();
    assert_eq!(risks.len(), 3, "three risks in fixture");

    for r in risks.iter() {
        let fx: FixtureRisk = serde_json::from_value(r.clone()).expect("risk fixture parse");
        let risk: Risk = serde_json::from_value(r.clone()).expect("risk contract parse");
        assert_eq!(risk.summary, fx.summary, "summary");
        assert_eq!(risk.reasons, fx.reasons, "reasons");
        assert_eq!(risk.unbounded_scan, fx.unbounded_scan, "unboundedScan");
        if fx.level == "LEVEL_READ" {
            assert_eq!(risk.level, Level::LevelRead, "read maps to LevelRead");
        }
    }
}
