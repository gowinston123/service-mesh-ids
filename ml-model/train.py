import numpy as np
from sklearn.ensemble import IsolationForest
from skl2onnx import convert_sklearn
from skl2onnx.common.data_types import FloatTensorType
import onnxruntime as rt

np.random.seed(42)

# 피처: [요청수/초, 요청크기(bytes), 경로길이, HTTP메서드(0=GET,1=POST,2=기타)]
normal = np.random.normal(
    loc=[5.0, 200.0, 10.0, 0.1],
    scale=[2.0, 50.0, 3.0, 0.1],
    size=(1000, 4)
).astype(np.float32)

normal[:, 0] = np.clip(normal[:, 0], 0.1, 20.0)
normal[:, 1] = np.clip(normal[:, 1], 50.0, 500.0)
normal[:, 2] = np.clip(normal[:, 2], 1.0, 30.0)
normal[:, 3] = np.clip(normal[:, 3], 0.0, 2.0)

print(f"학습 데이터: {normal.shape}")
print(f"피처 평균: {normal.mean(axis=0).round(2)}")

model = IsolationForest(
    n_estimators=50,
    contamination=0.05,
    max_samples=256,
    random_state=42
)
model.fit(normal)

# 검증 데이터
test = np.array([
    [100.0, 50.0,  50.0, 2.0],  # DDoS
    [50.0,  10.0, 100.0, 2.0],  # 스캐너
    [1.0,  200.0,   8.0, 0.0],  # 정상
    [3.0,  180.0,  12.0, 0.0],  # 정상
], dtype=np.float32)

pred  = model.predict(test)
score = model.score_samples(test)
print("\n검증 결과 (1=정상, -1=이상):")
for i, (p, s) in enumerate(zip(pred, score)):
    print(f"  샘플 {i+1}: {'정상' if p==1 else '이상'} (score: {s:.4f})")

# ONNX 변환
initial_type = [('float_input', FloatTensorType([None, 4]))]
onnx_model = convert_sklearn(
    model,
    initial_types=initial_type,
    target_opset={'': 12, 'ai.onnx.ml': 3}
)

path = '/tmp/isolation_forest.onnx'
with open(path, 'wb') as f:
    f.write(onnx_model.SerializeToString())

size = len(onnx_model.SerializeToString()) / 1024
print(f"\nONNX 모델 저장 완료: {size:.1f} KB → {path}")

# ONNX 추론 검증
sess = rt.InferenceSession(path)
input_name = sess.get_inputs()[0].name
out_names  = [o.name for o in sess.get_outputs()]
print(f"출력 노드: {out_names}")

results = sess.run(None, {input_name: test})
print("\nONNX 추론 결과:")
for i, label in enumerate(results[0]):
    print(f"  샘플 {i+1}: {'정상' if label==1 else '이상'} (label: {label})")

# 경량 모델 비교
print("\n=== 경량화 비교 ===")
for n_est, max_s in [(50, 256), (20, 128), (10, 64)]:
    m = IsolationForest(n_estimators=n_est, max_samples=max_s,
                        contamination=0.05, random_state=42)
    m.fit(normal)
    onx = convert_sklearn(m, initial_types=initial_type,
                          target_opset={'': 12, 'ai.onnx.ml': 3})
    size = len(onx.SerializeToString()) / 1024
    pred_test = m.predict(test)
    correct = sum(1 for p, e in zip(pred_test, [-1,-1,1,1]) if p==e)
    print(f"  n_estimators={n_est:2d}, max_samples={max_s:3d} → {size:6.1f} KB, 정확도: {correct}/4")
