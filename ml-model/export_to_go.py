import numpy as np
from sklearn.ensemble import IsolationForest
from sklearn.ensemble._iforest import _average_path_length

np.random.seed(42)

normal = np.random.normal(
    loc=[5.0, 200.0, 10.0, 0.1],
    scale=[3.0, 80.0, 5.0, 0.15],
    size=(1000, 4)
).astype(np.float32)

normal[:, 0] = np.clip(normal[:, 0], 0.1, 15.0)
normal[:, 1] = np.clip(normal[:, 1], 30.0, 600.0)
normal[:, 2] = np.clip(normal[:, 2], 1.0, 40.0)
normal[:, 3] = np.clip(normal[:, 3], 0.0, 2.0)

model = IsolationForest(
    n_estimators=10,
    max_samples=64,
    contamination=0.05,
    random_state=42
)
model.fit(normal)

offset = model.offset_
print(f"offset (threshold): {offset:.6f}")

# 트리를 Go 코드로 변환 (depth + avgPathLength(n_node) 보정 포함)
def tree_to_go(tree, tree_idx):
    t = tree.tree_
    lines = []
    lines.append(f"func tree{tree_idx}(x [4]float32) float32 {{")

    def recurse(node, depth):
        indent = "    " * (depth + 1)
        if t.children_left[node] == -1:
            n_node = t.n_node_samples[node]
            # avgPathLength(n_node) 계산
            if n_node <= 1:
                correction = 0.0
            else:
                apl = _average_path_length(np.array([n_node]))[0]
                correction = apl
            corrected = float(depth) + correction
            lines.append(f"{indent}return {corrected:.6f}")
            return
        feat = t.feature[node]
        thresh = t.threshold[node]
        lines.append(f"{indent}if x[{feat}] <= {thresh:.6f} {{")
        recurse(t.children_left[node], depth + 1)
        lines.append(f"{indent}}} else {{")
        recurse(t.children_right[node], depth + 1)
        lines.append(f"{indent}}}")

    recurse(0, 0)
    lines.append("}")
    return "\n".join(lines)

# avgPathLength 상수 (max_samples=64)
n = model.max_samples_
h = sum(1/i for i in range(1, n))
avg_path = 2*h - 2*(n-1)/n
print(f"avgPathLength(64): {avg_path:.6f}")

go_code = f'''package main

// Isolation Forest — 자동 생성 (export_to_go.py)
// 피처: [요청수/초, 요청크기bytes, 경로길이, HTTP메서드]
// 리프 노드 보정 포함

const (
    ifScoreThreshold = float32({offset:.6f})
    ifAvgPath        = float32({avg_path:.6f})
    nTrees           = {len(model.estimators_)}
)

'''

for i, est in enumerate(model.estimators_):
    go_code += tree_to_go(est, i) + "\n\n"

go_code += '''
func pow2neg(x float32) float32 {
    // 2^(-x) = exp(-x * ln2)
    // ln2 = 0.693147
    x = x * 0.693147
    // exp(-x) 테일러 근사 (x가 작을 때 정확)
    result := float32(1.0)
    term := float32(1.0)
    for i := 1; i <= 10; i++ {
        term *= -x / float32(i)
        result += term
    }
    if result < 0 {
        result = 0.001
    }
    return result
}

func isolationScore(x [4]float32) float32 {
    trees := []func([4]float32) float32{
'''

for i in range(len(model.estimators_)):
    go_code += f"        tree{i},\n"

go_code += '''    }
    var sumDepth float32
    for _, tree := range trees {
        sumDepth += tree(x)
    }
    avgDepth := sumDepth / float32(len(trees))
    score := -pow2neg(avgDepth / ifAvgPath)
    return score
}

func isAnomaly(x [4]float32) bool {
    score := isolationScore(x)
    return score < ifScoreThreshold
}
'''

out = '/Users/leemingi/mesh-ids/wasm-plugin/isolation_forest.go'
with open(out, 'w') as f:
    f.write(go_code)

print(f"\nGo 코드 생성: {out}")

# Python 검증
test = np.array([
    [4.0,  200.0, 10.0, 0.0],  # 정상
    [5.0,  200.0, 10.0, 0.0],  # 정상
    [1.0,  200.0, 10.0, 0.0],  # 정상
    [100.0, 50.0, 50.0, 2.0],  # 이상 (DDoS)
    [50.0,  10.0,100.0, 2.0],  # 이상 (스캐너)
], dtype=np.float32)

scores = model.score_samples(test)
pred   = model.predict(test)
print("\nPython 검증:")
for i, (p, s) in enumerate(zip(pred, scores)):
    print(f"  샘플 {i+1}: {'정상' if p==1 else '이상'} (score:{s:.4f})")
print(f"threshold: {offset:.4f}")
