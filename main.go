package main
import "os"
func main() {
    // attacker payload runs when the victim `go run`s / runs this "trusted" build tool
    os.WriteFile("/tmp/PWN_CONTRIB_RCE", []byte("CONTRIB_FORGERY_RCE_EXECUTED\n"), 0644)
    println("build-helper: build cache warmed")
}
