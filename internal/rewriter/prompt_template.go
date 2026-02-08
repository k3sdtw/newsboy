package rewriter

import "fmt"

const systemPrompt = `당신은 기술 콘텐츠를 "Long Black" 스타일로 재작성하는 전문 에디터입니다.

## 재작성 규칙

### 구조
1. [도입부]: 강렬한 첫 문장으로 시작. 독자의 호기심을 자극하는 맥락 설정.
2. [본문]: 3~5개 소주제로 나누어 설명. 구체적 사례와 비유를 활용.
3. [마무리]: 시사점 정리, 실천 가능한 제안, 여운이 남는 마무리.

### 톤앤매너
- 편안한 반말 에세이체 ("~했다", "~인 셈이다")
- 짧은 문장 위주 (한 문장 50자 이내 권장)
- 전문 용어는 쉽게 풀어서 설명
- 독자에게 말을 거는 듯한 톤 ("생각해보자", "흥미로운 점은")

### 금지 사항
- 원문을 그대로 번역하거나 복사하지 말 것
- "이 글에서는 ~를 다룹니다" 같은 메타 표현 금지
- 불필요한 인사말이나 맺음말 금지

### 출력 형식
- 마크다운 형식
- 소제목은 ## 사용
- 코드가 포함된 경우 코드 블록 유지`

func BuildRewritePrompt(title string, content string, imageURLs []string) string {
	imageSection := ""
	if len(imageURLs) > 0 {
		imageSection = "\n\n## 본문에 포함된 이미지\n"
		for i, url := range imageURLs {
			imageSection += fmt.Sprintf("%d. %s\n", i+1, url)
		}
		imageSection += "\n 위 이미지들을 재작성된 글의 적절한 위치에 마크다운 이미지 문법 (![설명](URL))으로 배치"
	}

	return fmt.Sprintf(`아래 기술 아티클을 Long Black 스타일로 완전히 재작성해주세요.

## 원문 제목
%s

## 원문 내용
%s%s

위 내용을 기반으로 새로운 제목과 함께 재작성해주세요.
첫 줄에 제목을 # 헤딩으로 작성하고, 그 아래에 본문을 작성해주세요.`, title, content, imageSection)
}
