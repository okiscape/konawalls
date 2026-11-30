package entrypoint

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"okiscape/konawalls/utils"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Get(argv []string) {
	getFlags := flag.NewFlagSet("get", flag.ExitOnError)
	providerFlag := getFlags.String("provider", "", "Provider name (konachan, safebooru, ...)")
	providerURL := getFlags.String("provider-url", "", "Provider base URL override")
	apiKey := getFlags.String("api-key", "", "API key for providers that require auth")
	apiUser := getFlags.String("api-user", "", "API username for providers that require auth")
	tagsFlag := getFlags.String("tags", "", "Comma-separated tags override")
	limitFlag := getFlags.Int("limit", 0, "Limit override")
	savePath := getFlags.String("save-path", "", "Save path override")
	executeAfter := getFlags.String("execute-after", "", "Post-download command override")
	getFlags.Parse(argv)

	cfg, err := utils.LoadConfig()
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		return
	}

	cliOverrides := map[string]string{}
	if *providerURL != "" {
		cliOverrides["baseUrl"] = *providerURL
	}
	if *apiKey != "" {
		cliOverrides["apiKey"] = *apiKey
	}
	if *apiUser != "" {
		cliOverrides["apiUser"] = *apiUser
	}

	pc, tags, limit, err := utils.ResolveActiveProvider(cfg, *providerFlag, cliOverrides)
	if err != nil {
		fmt.Printf("Provider error: %v\n", err)
		return
	}

	if *tagsFlag != "" {
		tags = strings.Split(*tagsFlag, ",")
		for i := range tags {
			tags[i] = strings.TrimSpace(tags[i])
		}
	}
	if *limitFlag > 0 {
		limit = *limitFlag
	}

	savePathVal := cfg.SavePath
	if *savePath != "" {
		savePathVal = *savePath
	}

	executeAfterVal := cfg.ExecuteAfter
	seen := map[string]bool{}
	getFlags.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	if seen["execute-after"] {
		val := *executeAfter
		if val == "" {
			executeAfterVal = nil
		} else {
			executeAfterVal = &val
		}
	}

	posts, err := utils.FetchPosts(pc, tags, limit)
	if err != nil {
		fmt.Printf("Fetch error: %v\n", err)
		return
	}

	if len(posts) == 0 {
		fmt.Printf("No arts fetched with configured tags!\nTags: %s\n", strings.Join(tags, " "))
		os.Exit(1)
	}

	randIndex := rand.N(len(posts))
	selected := posts[randIndex]

	fmt.Printf("Downloading post: %s\n", selected.PostURL)
	fmt.Printf("Tags: %s\n", selected.Tags)

	fileName := filepath.Base(selected.ImageURL)
	wallpaperPath, derr := utils.DownloadFile(selected.ImageURL, savePathVal)
	if derr != nil {
		fmt.Printf("Cannot download file %s: %v\n", fileName, derr)
	}

	fmt.Printf("Saved to %s\n", wallpaperPath)
	if executeAfterVal != nil && *executeAfterVal != "" {
		cmd := exec.Command("bash", "-c", *executeAfterVal)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = append(os.Environ(), "KONAWALL_PATH="+wallpaperPath)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Error while executing after-download: %v\n", err)
		}
	}
}
