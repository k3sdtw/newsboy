# Newsboy MVP Plan

## Context

한국의 "Long Black" 서비스에서 영감을 받은 개발자용 기술 콘텐츠 서비스.
테크 블로그 아티클을 수집하여 AI가 Long Black 스타일로 완전히 재작성하고, 마크다운으로 저장한다.

**MVP 범위:**
- Go CLI 도구
- 수동 URL 입력 → 스크래핑 → AI 재작성 → 마크다운 저장
- 각 단계 수동 확인/승인
- AI: HuggingFace 모델 (Ollama 로컬 or HuggingFace Inference API, 추상화)
- 최종 콘텐츠 언어: 한국어
- 로컬 폴더 저장 (외부 공개 없음)

---

## 프로젝트 구조

```
newsboy/
├── cmd/
│   └── newsboy/
│       └── main.go                    # 진입점
├── internal/
│   ├── cli/
│   │   ├── root.go                    # Root cobra command + 글로벌 플래그
│   │   ├── brew.go                    # brew 커맨드 (전체 파이프라인)
│   │   ├── fetch.go                   # fetch 커맨드 (스크래핑만)
│   │   ├── rewrite.go                 # rewrite 커맨드 (저장된 원문 재작성)
│   │   └── prompt.go                  # 인터랙티브 프롬프트 헬퍼
│   ├── scraper/
│   │   ├── scraper.go                 # ArticleScraper 인터페이스
│   │   └── trafilatura_scraper.go     # go-trafilatura 구현체
│   ├── rewriter/
│   │   ├── rewriter.go               # ArticleRewriter 인터페이스 + 팩토리
│   │   ├── ollama_rewriter.go         # Ollama 구현체
│   │   ├── huggingface_rewriter.go    # HuggingFace Inference API 구현체
│   │   └── prompt_template.go         # Long Black 스타일 프롬프트 템플릿
│   ├── formatter/
│   │   └── markdown_formatter.go      # 마크다운 포맷팅 (frontmatter 포함)
│   ├── storage/
│   │   └── file_storage.go            # 로컬 파일 저장/로드
│   └── config/
│       └── config.go                  # viper 기반 설정 로딩
├── .newsboy.yaml                      # 설정 파일 예시
├── go.mod
├── Makefile
└── .gitignore
```

---

## CLI 커맨드

| 커맨드 | 설명 |
|--------|------|
| `newsboy brew <url>` | 전체 파이프라인: fetch → rewrite → save (메인 커맨드) |
| `newsboy fetch <url>` | 아티클 스크래핑만 수행, 원문 텍스트 저장 |
| `newsboy rewrite <file>` | 저장된 원문 파일을 AI로 재작성 |

### `brew` 인터랙티브 플로우

```
$ newsboy brew https://engineering.example.com/blog/distributed-caching

[1/4] Fetching article...
  Title:  "Building a Distributed Cache at Scale"
  Length: 4,230 characters
  Preview: ...

? Proceed with this article? [Y/n]

[2/4] Raw text saved → output/raw/2025-12-15-building-a-distributed-cache.txt

? Review extracted text before rewriting? [y/N]

[3/4] Rewriting in Long Black style...
  Provider: ollama | Model: EEVE-Korean-Instruct-10.8B
  Preview: ...

? Save this rewritten article? [Y/n/r(retry)]

[4/4] Saved → output/2025-12-15-building-a-distributed-cache.md
```

---

## 핵심 컴포넌트

### 1. ArticleScraper (`internal/scraper/`)

- `go-trafilatura` 라이브러리 사용 (F1: 0.960, Go 최고 정확도)
- 메타데이터 자동 추출 (title, author, date, sitename)
- `ScrapedArticle` 구조체에 결과 저장

### 2. ArticleRewriter (`internal/rewriter/`)

- `ArticleRewriter` 인터페이스로 AI 프로바이더 추상화
- Ollama 구현체: `ollama/ollama/api` 공식 클라이언트
- HuggingFace 구현체: `hupe1980/go-huggingface` 클라이언트
- `NewArticleRewriter(providerName, modelName)` 팩토리 함수

### 3. Long Black 스타일 프롬프트

AI에게 다음 구조로 재작성 지시:
- **[도입부]**: 강렬한 첫 문장, 맥락 설명
- **[본문]**: 3~5개 소주제, 구체적 사례와 비유
- **[마무리]**: 시사점, 실천 제안, 여운 있는 마무리

톤앤매너: 반말 에세이체, 편안한 설명, 짧은 문장

### 4. Markdown Formatter (`internal/formatter/`)

YAML frontmatter (title, source_url, source_title, brewed_at) + 본문 + 원문 출처 링크

### 5. File Storage (`internal/storage/`)

```
output/
├── raw/                                    # 원문 텍스트
│   └── 2025-12-15-distributed-cache.txt
└── 2025-12-15-distributed-cache.md         # 최종 마크다운
```

파일명: `{날짜}-{slug}.md` 형식

---

## 설정 (`.newsboy.yaml`)

```yaml
provider:
  name: ollama                              # ollama | huggingface
  model: EEVE-Korean-Instruct-10.8B
  ollama_host: http://localhost:11434

output_dir: ./output

scraper:
  timeout_seconds: 30
```

환경변수 바인딩: `HUGGINGFACE_TOKEN`, `OLLAMA_HOST`

---

## 주요 의존성

| 라이브러리 | 용도 |
|-----------|------|
| `spf13/cobra` | CLI 프레임워크 |
| `spf13/viper` | 설정 관리 |
| `markusmobius/go-trafilatura` | 아티클 추출 (최고 정확도) |
| `ollama/ollama/api` | Ollama 클라이언트 |
| `hupe1980/go-huggingface` | HuggingFace API 클라이언트 |

---

## 추천 AI 모델

- **Ollama (로컬, 무료)**: `EEVE-Korean-Instruct-10.8B` (한국어 특화)
- **경량 대안**: `EEVE-Korean-2.8B` (낮은 VRAM)
- **HuggingFace**: `yanolja/EEVE-Korean-Instruct-10.8B-v1.0`

---

## 구현 단계

### Phase 1: 프로젝트 스캐폴드 + CLI 뼈대
- `go.mod` 초기화, 디렉토리 구조 생성
- cobra root command + version command
- viper 기반 config 로딩
- Makefile, .gitignore

### Phase 2: 아티클 스크래퍼
- `ArticleScraper` 인터페이스 + `TrafilaturaScraper` 구현
- `FileStorage` (SaveRawArticle, LoadRawArticle)
- `fetch` 커맨드 구현 (프리뷰 + 확인 프롬프트)

### Phase 3: AI 재작성기 (Ollama)
- `ArticleRewriter` 인터페이스 + `OllamaRewriter` 구현
- Long Black 스타일 프롬프트 템플릿 + 섹션 파서
- `MarkdownFormatter` 구현
- `rewrite` 커맨드 구현

### Phase 4: 전체 파이프라인 + HuggingFace
- `brew` 커맨드 (전체 파이프라인 + 인터랙티브)
- `HuggingFaceRewriter` 구현
- 프로바이더 팩토리 함수
- 진행 스피너 추가

### Phase 5: 마무리
- 에러 핸들링 강화
- 실제 테크 블로그 URL 10개 이상 테스트
- 프롬프트 품질 튜닝

---

## 검증 방법

1. `newsboy version` → 버전 출력 확인
2. `newsboy fetch <실제 테크블로그 URL>` → 아티클 추출 + raw 파일 저장 확인
3. `newsboy rewrite output/raw/<파일>` → AI 재작성 + 마크다운 저장 확인
4. `newsboy brew <URL>` → 전체 파이프라인 동작 확인
5. 다양한 소스 테스트: Medium, dev.to, 국내외 엔지니어링 블로그
