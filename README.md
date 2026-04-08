# Service Mesh IDS

> Envoy sidecar 내부에 Wasm 플러그인으로 AI 기반 실시간 네트워크 침입 탐지 시스템 구현

![Kubernetes](https://img.shields.io/badge/Kubernetes-1.35-326CE5?logo=kubernetes)
![Istio](https://img.shields.io/badge/Istio-1.23-466BB0?logo=istio)
![Go](https://img.shields.io/badge/TinyGo-wasm-00ADD8?logo=go)
![Python](https://img.shields.io/badge/Python-3.9-3776AB?logo=python)

---

## 핵심 성과

| 지표 | 수치 |
|------|------|
| 플러그인 오버헤드 | **< 1ms** (정상 트래픽 레이턴시 영향 없음) |
| 차단 처리 속도 | **7.2ms** (정상 응답 대비 83% 빠름) |
| 공격 시 처리량 | **5.9배 향상** (225 → 1329 rps) |
| ML 모델 크기 | **49.9 KB** (Wasm 플러그인 내장) |
| 탐지-차단 지연 | **0ms** (중앙 서버 없이 즉시 차단) |

---

## 아키텍처

```
외부 트래픽
    ↓
Istio Ingress Gateway
    ↓
Service (Kubernetes)
    ↓
Envoy sidecar (inbound)
├── Fixed Window IDS     ← Phase 2: 빈도 기반 탐지
├── Isolation Forest     ← Phase 4: ML 패턴 탐지
└── 정상 트래픽만 통과
    ↓
Application Container
```

---

## 탐지 방식

### 1. Fixed Window (규칙 기반)
- 단일 IP 과다 요청 탐지 (10초 윈도우)
- 분산 공격 탐지 (active_ips + global_count 동시 체크)

### 2. Isolation Forest (ML 기반)
- 피처: `[경로 길이, HTTP 메서드, User-Agent 길이, 헤더 수]`
- 정상 트래픽 1000개로 학습, 49.9KB 경량 모델
- 탐지 대상: 스캐너, 비정상 메서드, UA 없는 봇

```
정상: features:[10 0 9 11] score:-0.5582 → 200 통과
이상: features:[61 2 0 9]  score:-0.6654 → 429 차단
```

---

## 기술 스택

| 영역 | 기술 |
|------|------|
| 인프라 | Kubernetes (kind), Istio 1.23 |
| 플러그인 | TinyGo, proxy-wasm-go-sdk, Wasm |
| ML | Python, scikit-learn, Isolation Forest |
| 배포 | OCI 레지스트리, oras CLI |
| 모니터링 | Prometheus, Grafana |

---

## 실행 방법

### 사전 요구사항
- Docker Desktop
- kind, kubectl, istioctl
- TinyGo, oras
- Python 3.9+

### 클러스터 구축
```bash
kind create cluster --config kind-config.yaml --name mesh-ids
istioctl install --set profile=demo -y
kubectl label namespace default istio-injection=enabled
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/bookinfo.yaml
```

### 플러그인 빌드 및 배포
```bash
# ML 모델 학습 및 Go 코드 생성
python3 ml-model/train_final.py
python3 ml-model/export_to_go.py

# Wasm 플러그인 빌드
cd wasm-plugin
tinygo build -o plugin.wasm -scheduler=none -target=wasm-unknown .

# OCI 레지스트리에 푸시
tar czf plugin.wasm.tar.gz plugin.wasm
oras push localhost:5001/mesh-ids-plugin:latest \
  --plain-http \
  plugin.wasm.tar.gz:application/vnd.oci.image.layer.v1.tar+gzip

# WasmPlugin 배포
kubectl apply -f wasmplugin.yaml
```

### 모니터링
```bash
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/prometheus.yaml
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/grafana.yaml
kubectl port-forward svc/grafana 3000:3000 -n istio-system
```

---

## 벤치마크 결과

| 상태 | 평균 레이턴시 | p99 | 처리량 |
|------|-------------|-----|--------|
| Baseline (플러그인 없음) | 43.5ms | 83.9ms | 225 rps |
| Plugin (정상 트래픽) | 43.5ms | 83.0ms | 226 rps |
| Block (차단 트래픽) | 7.2ms | 92.3ms | 1329 rps |

> 측정 환경: ratings pod → details Envoy inbound (클러스터 내부), hey 500req / 10 concurrency

---

## 핵심 트러블슈팅

### gonnx Wasm 미지원
Wasm 환경에서 ONNX 런타임 라이브러리가 `hash/maphash` 패키지 미지원으로 사용 불가.  
→ Python sklearn 트리 구조를 Go 코드로 직접 변환하는 방식으로 해결.

### Isolation Forest 보정
sklearn은 `depth + avgPathLength(leaf_node_samples)` 보정을 적용.  
단순 depth 계산 시 Python과 score 불일치 발생.  
→ export_to_go.py에서 리프 노드 보정값을 미리 계산해 하드코딩.

### 포트포워딩 Envoy 우회
`kubectl port-forward`는 Envoy inbound 필터 체인을 우회해 플러그인 미작동.  
→ 클러스터 내부 ratings pod에서 hey 실행으로 실전 경로 측정.

---

## 프로젝트 구조

```
mesh-ids/
├── kind-config.yaml
├── wasm-plugin/
│   ├── main.go              # HTTP 요청 처리 + 피처 추출
│   ├── isolation_forest.go  # 자동 생성 IF 트리 Go 코드
│   └── go.mod
└── ml-model/
    ├── train_final.py       # Isolation Forest 학습
    └── export_to_go.py      # 트리 → Go 코드 변환
```

---

## 참고

- [proxy-wasm-go-sdk](https://github.com/tetratelabs/proxy-wasm-go-sdk)
- [Istio WasmPlugin](https://istio.io/latest/docs/reference/config/proxy_extensions/wasm-plugin/)
- [Isolation Forest (sklearn)](https://scikit-learn.org/stable/modules/generated/sklearn.ensemble.IsolationForest.html)
