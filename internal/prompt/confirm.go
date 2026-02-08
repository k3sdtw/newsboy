package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Confirm(question string) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("? %s [Y/n] ", question)

	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))

	return answer == "" || answer == "y" || answer == "yes"
}
