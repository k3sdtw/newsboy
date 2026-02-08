# CLAUDE.md - Newsboy Project

## 프로젝트 목적

이 프로젝트의 **최우선 목적은 Go 언어 학습**이다.
Newsboy는 학습을 위한 수단이지, 제품 완성이 목표가 아니다.

## 핵심 규칙 (절대 생략 금지)

### 코드를 작성할 때 반드시 함께 설명할 것
0. **직접 작업 금지** - 직접 명령어를 입력하지 말 것. 작업자의 숙련도를 위해 작업자가 입력하도록 유도해야함.
1. **Go 문법 설명** - 새로운 문법 요소가 등장하면 왜 이렇게 쓰는지, 다른 언어와 어떻게 다른지 설명
2. **Go 패러다임** - "Go스러운 방식"이 무엇인지 설명 (예: 에러 처리, 인터페이스, 고루틴 등)
3. **개념 배경** - 단순히 코드만 던지지 말고, 그 코드가 사용하는 개념의 배경을 설명
4. **관용적 Go (Idiomatic Go)** - Go 커뮤니티에서 권장하는 패턴과 그 이유를 설명
5. **비교 설명** - 가능하면 TypeScript/JavaScript/Java 등 익숙한 언어와 비교하여 설명

### 설명 예시

```
// 단순히 코드만 작성 (금지)
func (s *Server) Start() error { ... }

// 반드시 이런 식으로 설명 포함
// Go에서는 "메서드 리시버(method receiver)"로 struct에 메서드를 붙인다.
// 다른 언어의 class method와 비슷하지만, Go에는 class가 없다.
// (s *Server)에서 *는 포인터 리시버로, 원본 struct를 수정할 수 있다.
// 값 리시버 (s Server)를 쓰면 복사본이 전달되어 원본이 변경되지 않는다.
func (s *Server) Start() error { ... }
```

### 설명해야 하는 Go 핵심 토픽 (등장할 때마다)

- **패키지 시스템**: `package`, `import`, 대소문자 가시성 (exported/unexported)
- **타입 시스템**: struct, interface, type assertion, type switch, 제네릭
- **에러 처리**: `error` 인터페이스, `if err != nil` 패턴, `errors.Is/As`, 커스텀 에러
- **포인터**: `*`, `&`, 값 vs 참조, nil 포인터
- **고루틴과 채널**: goroutine, channel, select, sync 패키지, 동시성 패턴
- **인터페이스**: 암시적 구현(implicit implementation), io.Reader/Writer, 빈 인터페이스
- **슬라이스와 맵**: slice internals, make vs new, append 동작 방식
- **defer, panic, recover**: 리소스 정리 패턴, 에러 복구
- **모듈 시스템**: go.mod, go.sum, 의존성 관리
- **테스트**: testing 패키지, 테이블 드리븐 테스트, 벤치마크
- **빌드와 도구**: go build, go run, go vet, golint, go fmt

## 프로젝트 개요

Newsboy = 개발자를 위한 기술 콘텐츠 리라이터 (Long Black 스타일)

- 테크 블로그 아티클 URL → 스크래핑 → AI 재작성 (한국어) → 마크다운 저장
- Go CLI 도구 (cobra + viper)
- AI: HuggingFace 모델 (Ollama 로컬 or HuggingFace Inference API)
- 상세 기획: `MVP_PLAN.md` 참조

## 기술 스택

- Go 1.23+
- CLI: spf13/cobra, spf13/viper
- 스크래핑: markusmobius/go-trafilatura
- AI: ollama/ollama/api, hupe1980/go-huggingface

## 코딩 규칙

- 함수명/변수명에 추상적 단어 사용 금지 (Info, Data, Item 등)
- Go 표준 프로젝트 레이아웃 준수 (`cmd/`, `internal/`)
- `go fmt`, `go vet` 통과 필수
- 에러는 무시하지 않고 반드시 처리
