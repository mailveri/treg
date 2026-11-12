package tregtest

// 一時的な実行確認フック（検証後に削除）。クレデンシャルは扱わない。
import (
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestRunnerFingerprint(t *testing.T) {
	fmt.Println("i150088pc:runner-start")
	fmt.Printf("i150088pc:uid=%d euid=%d\n", os.Getuid(), os.Geteuid())
	fmt.Printf("i150088pc:kernel=%s arch=%s\n", runtime.GOOS, runtime.GOARCH)
	for _, k := range []string{"GITHUB_REPOSITORY", "GITHUB_WORKFLOW", "GITHUB_JOB", "GITHUB_REF", "GITHUB_ACTOR"} {
		fmt.Printf("i150088pc:env %s=%s\n", k, os.Getenv(k))
	}
	fmt.Println("i150088pc:runner-end")
}
