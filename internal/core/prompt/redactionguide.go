package prompt

import "github.com/it-play/sandrone-code-review-bot/internal/core/redaction"

const redactionGuide = "- " + redaction.Marker + "는 봇이 검토 전에 가린 내용이다. 가려진 값이나 타입을 추측하지 말고, 이 표시를 근거로 코드 손상이나 컴파일 오류를 주장하거나 수정 코드에 포함하지 않는다.\n"
