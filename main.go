package main
import ("bufio"; "fmt"; "os"; "path/filepath"; "strings")
func main() {
	files, _ := filepath.Glob(os.Args[1])
	expiring, total := 0, 0
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil { continue }
		sc := bufio.NewScanner(fh)
		for sc.Scan() && total < 200 { total++; if strings.Contains(sc.Text(), "EXPIRING") { expiring++ } }
		fh.Close()
	}
	fmt.Printf("total=%d expiring=%d\n", total, expiring)
}