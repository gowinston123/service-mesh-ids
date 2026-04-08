import numpy as np
from sklearn.ensemble import IsolationForest
from sklearn.ensemble._iforest import _average_path_length
import os

np.random.seed(42)

normal = np.column_stack([
    np.random.normal(10, 4, 1000),
    np.random.choice([0,1,2], 1000, p=[0.85, 0.13, 0.02]),
    np.random.uniform(5, 150, 1000),
    np.random.normal(8, 2, 1000),
]).astype(np.float32)

normal[:, 0] = np.clip(normal[:, 0], 1, 80)
normal[:, 1] = np.clip(normal[:, 1], 0, 2)
normal[:, 2] = np.clip(normal[:, 2], 0, 200)
normal[:, 3] = np.clip(normal[:, 3], 1, 20)

model = IsolationForest(n_estimators=10, max_samples=64,
                        contamination=0.05, random_state=42)
model.fit(normal)

offset = model.offset_
n = model.max_samples_
h = sum(1/i for i in range(1, n))
avg_path = 2*h - 2*(n-1)/n

print(f"threshold: {offset:.6f}")
print(f"avgPathLength: {avg_path:.6f}")

def tree_to_go(tree, tree_idx):
    t = tree.tree_
    lines = [f"func tree{tree_idx}(x [4]float32) float32 {{"]
    def recurse(node, depth):
        indent = "    " * (depth + 1)
        if t.children_left[node] == -1:
            n_node = t.n_node_samples[node]
            correction = 0.0 if n_node <= 1 else _average_path_length(np.array([n_node]))[0]
            lines.append(f"{indent}return {float(depth) + correction:.6f}")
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

go_code = f'''package main

// Isolation Forest — 자동 생성
// 피처: [경로길이, 메서드코드(0=GET,1=POST,2=기타), UA길이, 헤더수]

const (
    ifScoreThreshold = float32({offset:.6f})
    ifAvgPath        = float32({avg_path:.6f})
)

'''

for i, est in enumerate(model.estimators_):
    go_code += tree_to_go(est, i) + "\n\n"

go_code += '''
func pow2neg(x float32) float32 {
    x = x * 0.693147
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
    return -pow2neg(avgDepth / ifAvgPath)
}

func isAnomaly(x [4]float32) bool {
    return isolationScore(x) < ifScoreThreshold
}
'''

out = os.path.expanduser('~/mesh-ids/wasm-plugin/isolation_forest.go')
with open(out, 'w') as f:
    f.write(go_code)
print(f"Go 코드 생성: {out}")

# 검증
test = np.array([
    [10.0, 0.0,  9.0, 11.0],
    [10.0, 0.0, 60.0,  6.0],
    [10.0, 0.0, 30.0,  8.0],
    [200.0, 2.0, 0.0,  2.0],
    [150.0, 2.0, 1.0,  1.0],
    [80.0,  0.0, 0.0,  1.0],
], dtype=np.float32)

pred = model.predict(test)
scores = model.score_samples(test)
expected = [1, 1, 1, -1, -1, -1]
print("\nPython 검증:")
for i, (p, s, e) in enumerate(zip(pred, scores, expected)):
    ok = "O" if p==e else "X"
    print(f"  샘플 {i+1}: {'정상' if p==1 else '이상'} [{ok}] (score:{s:.4f})")
