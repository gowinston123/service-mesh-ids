# Service Mesh IDS

> AI-powered real-time intrusion detection system embedded in Envoy sidecar as a Wasm plugin.

[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.35-326CE5?logo=kubernetes)](https://kubernetes.io)
[![Istio](https://img.shields.io/badge/Istio-1.23-466BB0?logo=istio)](https://istio.io)
[![Go](https://img.shields.io/badge/TinyGo-wasm-00ADD8?logo=go)](https://tinygo.org)
[![Python](https://img.shields.io/badge/Python-3.9-3776AB?logo=python)](https://python.org)

---

## Key Results

| Metric | Value |
|--------|-------|
| Plugin overhead | **< 1ms** (zero latency impact on normal traffic) |
| Block response time | **7.2ms** (83% faster than normal response) |
| Throughput under attack | **5.9× improvement** (225 → 1329 rps) |
| ML model size | **49.9 KB** (embedded inside Wasm plugin) |
| Detection-to-block latency | **0ms** (no central server, inline blocking) |

---

## Architecture

```
Inbound Traffic
      ↓
Istio Ingress Gateway
      ↓
Service (Kubernetes)
      ↓
Envoy sidecar (inbound filter chain)
├── Fixed Window IDS      ← Rule-based: rate limiting per IP / global
├── Isolation Forest      ← ML-based: anomaly detection
└── Pass: normal traffic only
      ↓
Application Container
```

The ML model (Isolation Forest) is **compiled into the Wasm binary** — no external inference server, no network round-trips, zero latency overhead.

---

## Detection Methods

### 1. Fixed Window (Rule-based)

- Per-IP rate limiting (10s window)
- Distributed attack detection (active IPs + global request count)

### 2. Isolation Forest (ML-based)

- Features: `[path length, HTTP method, User-Agent length, header count]`
- Trained on 1,000 normal traffic samples → 49.9KB lightweight model
- Targets: scanners, abnormal HTTP methods, bots with no User-Agent

```
Normal: features:[10 0 9 11]  score:-0.5582 → HTTP 200 (pass)
Attack: features:[61 2 0 9]   score:-0.6654 → HTTP 429 (block)
```

---

## Tech Stack

| Layer | Technology |
|-------|------------|
| Infrastructure | Kubernetes (kind), Istio 1.23 |
| Plugin | TinyGo, proxy-wasm-go-sdk, WebAssembly |
| ML | Python, scikit-learn, Isolation Forest |
| Deployment | OCI registry, oras CLI |
| Monitoring | Prometheus, Grafana |

---

## Benchmark

| State | Avg Latency | p99 | Throughput |
|-------|-------------|-----|------------|
| Baseline (no plugin) | 43.5ms | 83.9ms | 225 rps |
| Plugin (normal traffic) | 43.5ms | 83.0ms | 226 rps |
| Block (attack traffic) | 7.2ms | 92.3ms | 1329 rps |

> Measured: ratings pod → details Envoy inbound (in-cluster), hey 500req / 10 concurrency

---

## Key Engineering Decisions

### ML Model in Wasm

**Problem:** ONNX runtime unavailable in Wasm — `hash/maphash` package unsupported by TinyGo.

**Solution:** Exported the sklearn Isolation Forest tree structure as raw Go code via `export_to_go.py`, then compiled it directly into the Wasm binary. No runtime dependency.

### Isolation Forest Score Correction

**Problem:** sklearn applies `depth + avgPathLength(leaf_node_samples)` correction. Simple depth calculation produced score mismatch between Python and Go.

**Solution:** Pre-computed leaf node correction values in `export_to_go.py` and hardcoded them into generated Go code.

### Port-forward Bypasses Envoy

**Problem:** `kubectl port-forward` bypasses Envoy's inbound filter chain, so the plugin was not invoked during benchmarks.

**Solution:** Ran `hey` from inside the ratings pod to route traffic through the real Envoy path.

---

## Quick Start

### Prerequisites

- Docker Desktop
- kind, kubectl, istioctl
- TinyGo, oras
- Python 3.9+

### 1. Create Cluster

```bash
kind create cluster --config kind-config.yaml --name mesh-ids
istioctl install --set profile=demo -y
kubectl label namespace default istio-injection=enabled
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/bookinfo.yaml
```

### 2. Build & Deploy Plugin

```bash
# Train ML model and generate Go code
python3 ml-model/train_final.py
python3 ml-model/export_to_go.py

# Build Wasm plugin
cd wasm-plugin
tinygo build -o plugin.wasm -scheduler=none -target=wasm-unknown .

# Push to local OCI registry
tar czf plugin.wasm.tar.gz plugin.wasm
oras push localhost:5001/mesh-ids-plugin:latest \
  --plain-http \
  plugin.wasm.tar.gz:application/vnd.oci.image.layer.v1.tar+gzip

# Deploy WasmPlugin CR
kubectl apply -f wasmplugin.yaml
```

### 3. Monitoring

```bash
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/prometheus.yaml
kubectl apply -f https://raw.githubusercontent.com/istio/istio/release-1.23/samples/addons/grafana.yaml
kubectl port-forward svc/grafana 3000:3000 -n istio-system
```

---

## Project Structure

```
mesh-ids/
├── kind-config.yaml
├── wasm-plugin/
│   ├── main.go               # HTTP request processing + feature extraction
│   ├── isolation_forest.go   # Auto-generated IF tree (Go code)
│   └── go.mod
└── ml-model/
    ├── train_final.py        # Isolation Forest training
    └── export_to_go.py       # Tree → Go code export
```

---

## References

- [proxy-wasm-go-sdk](https://github.com/tetratelabs/proxy-wasm-go-sdk)
- [Istio WasmPlugin](https://istio.io/latest/docs/reference/config/proxy_extensions/wasm-plugin/)
- [Isolation Forest (sklearn)](https://scikit-learn.org/stable/modules/generated/sklearn.ensemble.IsolationForest.html)

---

<details>
<summary>한국어 README</summary>

## 핵심 성과

| 지표 | 수치 |
|------|------|
| 플러그인 오버헤드 | **< 1ms** (정상 트래픽 레이턴시 영향 없음) |
| 차단 처리 속도 | **7.2ms** (정상 응답 대비 83% 빠름) |
| 공격 시 처리량 | **5.9배 향상** (225 → 1329 rps) |
| ML 모델 크기 | **49.9 KB** (Wasm 플러그인 내장) |
| 탐지-차단 지연 | **0ms** (중앙 서버 없이 즉시 차단) |

## 탐지 방식

### 1. Fixed Window (규칙 기반)
- 단일 IP 과다 요청 탐지 (10초 윈도우)
- 분산 공격 탐지 (active_ips + global_count 동시 체크)

### 2. Isolation Forest (ML 기반)
- 피처: `[경로 길이, HTTP 메서드, User-Agent 길이, 헤더 수]`
- 정상 트래픽 1000개로 학습, 49.9KB 경량 모델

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

</details>
