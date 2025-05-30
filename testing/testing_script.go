package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var testProjects = []struct {
	Name        string
	RepoURL     string
	ProjectType string
}{
	{
		Name:        "Strobes Vulnerable NextJS",
		RepoURL:     "https://github.com/strobes-security/nextjs-vulnerable-app",
		ProjectType: "vulnerable",
	},
	{
		Name:        "OS Portfolio",
		RepoURL:     "https://github.com/DiegoDialga/OSPortfolio",
		ProjectType: "portfolio",
	},
	{
		Name:        "Mazeway",
		RepoURL:     "https://github.com/mazeway-dev/Mazeway",
		ProjectType: "portfolio",
	},
	{
		Name:        "DY Comps",
		RepoURL:     "https://github.com/programming-with-ia/dy-comps",
		ProjectType: "portfolio",
	},
	{
		Name:        "Shadcn Portfolio",
		RepoURL:     "https://github.com/techwithanirudh/shadcn-portfolio",
		ProjectType: "portfolio",
	},
	{
		Name:        "Language Guesser",
		RepoURL:     "https://github.com/julianofirme/lang-guessr",
		ProjectType: "tool",
	},
	{
		Name:        "P Vercel Portfolio",
		RepoURL:     "https://github.com/pranshu05/pranshu05.vercel.app",
		ProjectType: "portfolio",
	},
	{
		Name:        "Clean NextJS Project",
		RepoURL:     "https://github.com/sanity-io/sanity-template-nextjs-clean",
		ProjectType: "template",
	},
	{
		Name:        "Vercel Commerce",
		RepoURL:     "https://github.com/vercel/commerce",
		ProjectType: "enterprise",
	},
	{
		Name:        "Vercel Commerce",
		RepoURL:     "https://github.com/pranshu05/pranshu05.vercel.app",
		ProjectType: "enterprise",
	},
	{
		Name:        "R4UL UI",
		RepoURL:     "https://github.com/R4ULtv/ui",
		ProjectType: "ui_library",
	},
	{
		Name:        "AI Chatbot",
		RepoURL:     "https://github.com/j-casimiro/ai-chatbot",
		ProjectType: "ai_chat",
	},
	{
		Name:        "Shadcn Themes",
		RepoURL:     "https://github.com/subhadeeproy3902/shadcnthemes",
		ProjectType: "ui_library",
	},
	{
		Name:        "NextJS MUI Blog Starter",
		RepoURL:     "https://github.com/muhimasri/nextjs-mui-blog-starter",
		ProjectType: "blog",
	},
	{
		Name:        "DIY Analytics",
		RepoURL:     "https://github.com/heysagnik/diy-analytics",
		ProjectType: "analytics",
	},
	{
		Name:        "Namer UI",
		RepoURL:     "https://github.com/Northstrix/namer-ui",
		ProjectType: "utility",
	},
	{
		Name:        "GOH23 Akira MMD",
		RepoURL:     "https://github.com/GOH23/Akira-MMD",
		ProjectType: "creative",
	},
	{
		Name:        "MVP Blocks",
		RepoURL:     "https://github.com/subhadeeproy3902/mvpblocks",
		ProjectType: "ui_library",
	},
	{
		Name:        "Cardboards",
		RepoURL:     "https://github.com/klstein7/cardboards",
		ProjectType: "business",
	},
	{
		Name:        "Plum Cave",
		RepoURL:     "https://github.com/Northstrix/plum-cave",
		ProjectType: "fictional_business",
	},
	{
		Name:        "Grego",
		RepoURL:     "https://github.com/shenlu89/grego",
		ProjectType: "weather",
	},
	{
		Name:        "Nakafa Website",
		RepoURL:     "https://github.com/nabilfatih/nakafa.com",
		ProjectType: "portfolio",
	},
	{
		Name:        "NextJS Hackathon",
		RepoURL:     "https://github.com/anay-208/nextjs-hackathon",
		ProjectType: "hackathon",
	},
	{
		Name:        "Anantastra",
		RepoURL:     "https://github.com/Uniquearjav/anantastra",
		ProjectType: "hackathon",
	},
	{
		Name:        "NextJS Messenger",
		RepoURL:     "https://github.com/mohamad-21/nextjs-messenger",
		ProjectType: "messaging",
	},
	{
		Name:        "Dental Clinic",
		RepoURL:     "https://github.com/Ruhanpaco/dental-clinic",
		ProjectType: "healthcare",
	},
	{
		Name:        "Hackathon Countdown",
		RepoURL:     "https://github.com/AndrewVoirol/HackathonCountdown",
		ProjectType: "utility",
	},
	{
		Name:        "NextJS Enrollment",
		RepoURL:     "https://github.com/e2e2a/nextjs-enrollment",
		ProjectType: "education",
	},
	{
		Name:        "8bitcn UI",
		RepoURL:     "https://github.com/TheOrcDev/8bitcn-ui",
		ProjectType: "ui_library",
	},
	{
		Name:        "File Tools",
		RepoURL:     "https://github.com/tarunkorat/FileTools",
		ProjectType: "utility",
	},
	{
		Name:        "Cosmic Spotify Clone",
		RepoURL:     "https://github.com/cosmicjs/cosmic-spotify-clone",
		ProjectType: "multimedia",
	},
	{
		Name:        "Task Pilot",
		RepoURL:     "https://github.com/Kei-K23/task-pilot",
		ProjectType: "productivity",
	},
	{
		Name:        "Turbo Starter",
		RepoURL:     "https://github.com/ProductOfAmerica/turbo-starter",
		ProjectType: "starter_template",
	},
	{
		Name:        "Lang Guessr",
		RepoURL:     "https://github.com/julianofirme/lang-guessr",
		ProjectType: "game",
	},
	{
		Name:        "DY Components",
		RepoURL:     "https://github.com/programming-with-ia/dy-comps",
		ProjectType: "ui_library",
	},
	{
		Name:        "Algorithm Visualizer",
		RepoURL:     "https://github.com/Ruhanpaco/Algorithm-Visualizer",
		ProjectType: "educational",
	},
	{
		Name:        "XVote",
		RepoURL:     "https://github.com/r2hu1/xvote",
		ProjectType: "voting",
	},
	{
		Name:        "Cat Type",
		RepoURL:     "https://github.com/icantcodefyi/cattype",
		ProjectType: "game",
	},
	{
		Name:        "Isaac Blog",
		RepoURL:     "https://github.com/katongole-isaac/blog",
		ProjectType: "blog",
	},
	{
		Name:        "Mail App",
		RepoURL:     "https://github.com/EvanTechDev/Mail",
		ProjectType: "messaging",
	},
	{
		Name:        "CraftCanvas MC Website",
		RepoURL:     "https://github.com/CraftCanvasMC/Website",
		ProjectType: "gaming_website",
	},
	{
		Name:        "Diagram Tool",
		RepoURL:     "https://github.com/icantcodefyi/diagram",
		ProjectType: "utility",
	},
	{
		Name:        "Shakhor Electronics Store",
		RepoURL:     "https://github.com/Northstrix/shakhor-fictional-electronics-store",
		ProjectType: "fictional_business",
	},
	{
		Name:        "AI Debates",
		RepoURL:     "https://github.com/dreamy32/aidebates",
		ProjectType: "ai_entertainment",
	},
	{
		Name:        "Shining Yam Restaurant",
		RepoURL:     "https://github.com/Northstrix/shining-yam-fictional-restaurant",
		ProjectType: "fictional_business",
	},
	{
		Name:        "Shopify Next.js",
		RepoURL:     "https://github.com/saidMounaim/shopify-next",
		ProjectType: "ecommerce",
	},
	{
		Name:        "Gitglance",
		RepoURL:     "https://github.com/devxprite/Gitglance",
		ProjectType: "developer_tools",
	},
	{
		Name:        "LLMs Speed Test",
		RepoURL:     "https://github.com/R4ULtv/llms-speed-test",
		ProjectType: "developer_tools",
	},
	{
		Name:        "Soos Catom",
		RepoURL:     "https://github.com/Northstrix/soos-catom",
		ProjectType: "fictional_business",
	},
	{
		Name:        "Instagram Posts Generator",
		RepoURL:     "https://github.com/Aniket-508/instagram-posts-generator",
		ProjectType: "creative",
	},
}

type ScanResult struct {
	// Project Information
	Project     string `json:"project"`
	ProjectType string `json:"project_type"`
	RepoURL     string `json:"repo_url"`

	// Vulnerability Detection Results
	VulnCount int `json:"vulnerability_count"`

	// Scanner-specific vulnerability breakdown
	DependencyVulns    int `json:"dependency_vulnerabilities"`
	CodeVulns          int `json:"code_vulnerabilities"`
	DatabaseExposures  int `json:"database_exposures"`
	EventHandlerIssues int `json:"event_handler_issues"`

	// Package analysis details
	PackagesAnalyzed    int `json:"packages_analyzed"`
	VulnerablePackages  int `json:"vulnerable_packages"`
	DevPackagesAnalyzed int `json:"dev_packages_analyzed"`
	VulnDevPackages     int `json:"vulnerable_dev_packages"`

	// Time and Resource Metrics (raw data from scanner)
	ExecTime    float64 `json:"execution_time_seconds"`
	MemoryUsage float64 `json:"memory_usage_mb"`
	Goroutines  int     `json:"goroutines_count"`

	// Scanner success metrics
	ScannerExitCode   int    `json:"scanner_exit_code"`
	OutputSize        int    `json:"output_size_bytes"`
	ScanSuccess       bool   `json:"scan_success"`
	ReportGenerated   bool   `json:"report_generated"`
	Timestamp         string `json:"scan_timestamp"`
	FormattedDuration string `json:"formatted_duration"`
}

// Summary statistics for research analysis - removed severity metrics
type TestSummary struct {
	TotalProjects      int     `json:"total_projects"`
	AverageExecTime    float64 `json:"average_execution_time"`
	TotalVulnsFound    int     `json:"total_vulnerabilities_found"`
	AvgVulnsPerProject float64 `json:"average_vulnerabilities_per_project"`
	SuccessRate        float64 `json:"scan_success_rate"`
	AvgDependencyVulns float64 `json:"average_dependency_vulnerabilities"`
	AvgCodeVulns       float64 `json:"average_code_vulnerabilities"`
	AvgMemoryUsage     float64 `json:"average_memory_usage_mb"`
	AvgGoroutines      float64 `json:"average_goroutines"`
}

func main() {
	fmt.Println("Starting comprehensive security scanner evaluation...")
	fmt.Printf("Testing %d repositories across multiple categories:\n", len(testProjects))
	fmt.Println("- Vulnerability detection patterns")
	fmt.Println("- Time and resource metrics")
	fmt.Println("- Code scanner efficiency")
	fmt.Println("- Scalability assessment")
	fmt.Println("- Category-based analysis")
	fmt.Println()

	// Print repository categories
	categories := make(map[string]int)
	for _, project := range testProjects {
		categories[project.ProjectType]++
	}

	fmt.Println("Repository Categories:")
	for category, count := range categories {
		fmt.Printf("- %s: %d repositories\n", category, count)
	}
	fmt.Println()

	// Ensure reports directory exists
	os.MkdirAll("./reports", 0755)

	var results []ScanResult
	var failedScans []string
	successCount := 0

	// Estimate total time
	fmt.Printf("Estimated total time: %d-%d minutes\n", len(testProjects)*1, len(testProjects)*3)
	fmt.Println("Note: You can interrupt with Ctrl+C and partial results will be saved")
	fmt.Println()

	startTime := time.Now()

	// Run scans on all projects with progress tracking
	for i, project := range testProjects {
		fmt.Printf("\n[%d/%d] Running scan: %s\n", i+1, len(testProjects), project.Name)
		fmt.Printf("Repository: %s\n", project.RepoURL)
		fmt.Printf("Project Category: %s\n", project.ProjectType)

		result := runScan(project)

		if result.ScanSuccess {
			successCount++
			results = append(results, result)
			fmt.Printf("✅ Scan completed successfully\n")
		} else {
			failedScans = append(failedScans, project.Name)
			results = append(results, result) // Still save failed results for analysis
			fmt.Printf("❌ Scan failed but data captured\n")
		}

		// Print progress summary
		elapsed := time.Since(startTime)
		avgTimePerScan := elapsed.Seconds() / float64(i+1)
		estimatedRemaining := time.Duration(avgTimePerScan*float64(len(testProjects)-(i+1))) * time.Second

		fmt.Printf("Progress: %d/%d completed (%d successful) | Elapsed: %v | Est. remaining: %v\n",
			i+1, len(testProjects), successCount, elapsed.Round(time.Second), estimatedRemaining.Round(time.Second))

		// Print immediate results
		printScanSummary(result)

		// Save intermediate results every 10 scans
		if (i+1)%10 == 0 {
			fmt.Println("\n💾 Saving intermediate results...")
			saveIntermediateResults(results, i+1)
		}
	}

	totalElapsed := time.Since(startTime)

	fmt.Printf("\n🎉 All scans completed in %v\n", totalElapsed.Round(time.Second))
	fmt.Printf("Success rate: %d/%d (%.1f%%)\n", successCount, len(testProjects),
		float64(successCount)/float64(len(testProjects))*100)

	if len(failedScans) > 0 {
		fmt.Printf("Failed scans: %v\n", failedScans)
	}

	// Generate summary statistics
	summary := generateSummary(results)

	// Save detailed results
	saveResults(results, summary)

	// Print final summary
	printFinalSummary(summary)
}

func runScan(project struct {
	Name        string
	RepoURL     string
	ProjectType string
}) ScanResult {

	// Build the exact command you specified with -p flag for performance metrics
	reportPath := fmt.Sprintf("./reports/%s.pdf", strings.ReplaceAll(project.Name, " ", "_"))
	cmd := exec.Command("go", "run", "main.go", "scan", project.RepoURL, "-v", "-p", "-o", reportPath)

	fmt.Printf("Executing command: %s\n", strings.Join(cmd.Args, " "))

	output, err := cmd.CombinedOutput()

	// Parse time and resource metrics from scanner output instead of calculating ourselves
	memoryUsage, goroutines, scannerTime := extractPerformanceMetrics(output)

	// Print the raw output for debugging
	fmt.Printf("\n=== RAW SCANNER OUTPUT FOR %s ===\n", project.Name)
	fmt.Printf("Output length: %d bytes\n", len(output))
	fmt.Printf("Exit code: %d\n", func() int {
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				return exitError.ExitCode()
			}
			return -1
		}
		return 0
	}())

	if err != nil {
		fmt.Printf("Command error: %v\n", err)
	}

	fmt.Println("--- START OUTPUT ---")
	fmt.Print(string(output))
	fmt.Println("--- END OUTPUT ---")
	fmt.Println()

	// Parse scanner output with debugging
	vulnCount := extractVulnerabilityCount(output)

	fmt.Printf("=== PARSING RESULTS FOR %s ===\n", project.Name)
	fmt.Printf("Extracted vulnerability count: %d\n", vulnCount)

	// Extract scanner-specific metrics
	packagesAnalyzed, vulnerablePackages, devPackagesAnalyzed, vulnDevPackages,
		databaseExposures, eventHandlerIssues, codeVulns, scanSuccess, reportGenerated := extractScannerMetrics(output)

	fmt.Printf("Scanner metrics:\n")
	fmt.Printf("  - Packages analyzed: %d (vulnerable: %d)\n", packagesAnalyzed, vulnerablePackages)
	fmt.Printf("  - Dev packages analyzed: %d (vulnerable: %d)\n", devPackagesAnalyzed, vulnDevPackages)
	fmt.Printf("  - Database exposures: %d\n", databaseExposures)
	fmt.Printf("  - Event handler issues: %d\n", eventHandlerIssues)
	fmt.Printf("  - Code vulnerabilities: %d\n", codeVulns)
	fmt.Printf("  - Scan success: %t\n", scanSuccess)
	fmt.Printf("  - Report generated: %t\n", reportGenerated)
	fmt.Printf("Time and resource metrics from scanner:\n")
	fmt.Printf("  - Scanner reported time: %.3f seconds\n", scannerTime)
	fmt.Printf("  - Scanner reported memory: %.2f MB\n", memoryUsage)
	fmt.Printf("  - Scanner reported goroutines: %d\n", goroutines)
	fmt.Println()

	// Calculate dependency vulnerabilities
	dependencyVulns := vulnCount - codeVulns

	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
	}

	return ScanResult{
		Project:     project.Name,
		ProjectType: project.ProjectType,
		RepoURL:     project.RepoURL,
		VulnCount:   vulnCount,

		// Scanner-specific breakdown
		DependencyVulns:    dependencyVulns,
		CodeVulns:          codeVulns,
		DatabaseExposures:  databaseExposures,
		EventHandlerIssues: eventHandlerIssues,

		// Package analysis
		PackagesAnalyzed:    packagesAnalyzed,
		VulnerablePackages:  vulnerablePackages,
		DevPackagesAnalyzed: devPackagesAnalyzed,
		VulnDevPackages:     vulnDevPackages,

		// Time and resource metrics (raw data from scanner)
		ExecTime:    scannerTime,
		MemoryUsage: memoryUsage,
		Goroutines:  goroutines,

		// Success metrics
		ScannerExitCode:   exitCode,
		OutputSize:        len(output),
		ScanSuccess:       scanSuccess,
		ReportGenerated:   reportGenerated,
		Timestamp:         time.Now().Format(time.RFC3339),
		FormattedDuration: formatDuration(time.Duration(scannerTime * float64(time.Second))),
	}
}

func extractVulnerabilityCount(output []byte) int {
	outputStr := string(output)
	totalVulns := 0

	fmt.Printf("DEBUG: Extracting vulnerability count from output...\n")

	// Parse dependency vulnerabilities
	depVulnPattern := regexp.MustCompile(`Total vulnerabilities:\s+(\d+)`)
	matches := depVulnPattern.FindAllStringSubmatch(outputStr, -1)
	fmt.Printf("DEBUG: Found %d 'Total vulnerabilities' matches\n", len(matches))

	for i, match := range matches {
		if len(match) > 1 {
			if count, err := strconv.Atoi(match[1]); err == nil {
				fmt.Printf("DEBUG: Match %d: Total vulnerabilities: %d\n", i+1, count)
				totalVulns += count
			}
		}
	}

	// Parse code scan issues (Database URL exposures and Inline Event Handlers)
	dbUrlPattern := regexp.MustCompile(`Database URL Exposures \((\d+) found\)`)
	if match := dbUrlPattern.FindStringSubmatch(outputStr); len(match) > 1 {
		if count, err := strconv.Atoi(match[1]); err == nil {
			fmt.Printf("DEBUG: Database URL exposures: %d\n", count)
			totalVulns += count
		}
	}

	eventHandlerPattern := regexp.MustCompile(`Inline Event Handlers \((\d+) found\)`)
	if match := eventHandlerPattern.FindStringSubmatch(outputStr); len(match) > 1 {
		if count, err := strconv.Atoi(match[1]); err == nil {
			fmt.Printf("DEBUG: Event handler issues: %d\n", count)
			totalVulns += count
		}
	}

	fmt.Printf("DEBUG: Total vulnerability count: %d\n", totalVulns)
	return totalVulns
}

// Extract detailed scanner metrics specific to your tool's output
func extractScannerMetrics(output []byte) (int, int, int, int, int, int, int, bool, bool) {
	outputStr := string(output)

	fmt.Printf("DEBUG: Extracting scanner metrics...\n")

	// Extract package analysis data
	packagesAnalyzed := 0
	vulnerablePackages := 0
	devPackagesAnalyzed := 0
	vulnDevPackages := 0

	// Parse regular packages
	if match := regexp.MustCompile(`Packages analyzed:\s+(\d+)`).FindStringSubmatch(outputStr); len(match) > 1 {
		packagesAnalyzed, _ = strconv.Atoi(match[1])
		fmt.Printf("DEBUG: Packages analyzed: %d\n", packagesAnalyzed)
	} else {
		fmt.Printf("DEBUG: No 'Packages analyzed' pattern found\n")
	}

	if match := regexp.MustCompile(`Vulnerable packages:\s+(\d+)`).FindStringSubmatch(outputStr); len(match) > 1 {
		vulnerablePackages, _ = strconv.Atoi(match[1])
		fmt.Printf("DEBUG: Vulnerable packages: %d\n", vulnerablePackages)
	} else {
		fmt.Printf("DEBUG: No 'Vulnerable packages' pattern found\n")
	}

	// Parse dev dependencies (look for the section after "Scanning devDependencies")
	devSectionRegex := regexp.MustCompile(`Scanning devDependencies.*?Packages analyzed:\s+(\d+).*?Vulnerable packages:\s+(\d+)`)
	if matches := devSectionRegex.FindStringSubmatch(outputStr); len(matches) > 2 {
		devPackagesAnalyzed, _ = strconv.Atoi(matches[1])
		vulnDevPackages, _ = strconv.Atoi(matches[2])
		fmt.Printf("DEBUG: Dev packages analyzed: %d, vulnerable: %d\n", devPackagesAnalyzed, vulnDevPackages)
	} else {
		fmt.Printf("DEBUG: No dev dependencies section found\n")
	}

	// Extract code scan specific issues
	databaseExposures := 0
	eventHandlerIssues := 0

	if match := regexp.MustCompile(`Database URL Exposures \((\d+) found\)`).FindStringSubmatch(outputStr); len(match) > 1 {
		databaseExposures, _ = strconv.Atoi(match[1])
		fmt.Printf("DEBUG: Database exposures: %d\n", databaseExposures)
	} else {
		fmt.Printf("DEBUG: No 'Database URL Exposures' pattern found\n")
	}

	if match := regexp.MustCompile(`Inline Event Handlers \((\d+) found\)`).FindStringSubmatch(outputStr); len(match) > 1 {
		eventHandlerIssues, _ = strconv.Atoi(match[1])
		fmt.Printf("DEBUG: Event handler issues: %d\n", eventHandlerIssues)
	} else {
		fmt.Printf("DEBUG: No 'Inline Event Handlers' pattern found\n")
	}

	// Check scan success indicators
	scanSuccess := strings.Contains(outputStr, "Scan terminated successfully")
	reportGenerated := strings.Contains(outputStr, "Report generated successfully")

	fmt.Printf("DEBUG: Scan success: %t, Report generated: %t\n", scanSuccess, reportGenerated)

	return packagesAnalyzed, vulnerablePackages, devPackagesAnalyzed, vulnDevPackages,
		databaseExposures, eventHandlerIssues, databaseExposures + eventHandlerIssues,
		scanSuccess, reportGenerated
}

// Extract time and resource metrics from scanner output with -p flag
func extractPerformanceMetrics(output []byte) (float64, int, float64) {
	outputStr := string(output)

	fmt.Printf("DEBUG: Extracting time and resource metrics from scanner output...\n")

	// Extract memory usage - pattern: "Memory used: X.XX MB"
	memoryUsage := 0.0
	if match := regexp.MustCompile(`Memory used:\s+([0-9.]+) MB`).FindStringSubmatch(outputStr); len(match) > 1 {
		if mem, err := strconv.ParseFloat(match[1], 64); err == nil {
			memoryUsage = mem
			fmt.Printf("DEBUG: Scanner reported memory usage: %.2f MB\n", memoryUsage)
		}
	} else {
		fmt.Printf("DEBUG: No 'Memory used' pattern found\n")
	}

	// Extract goroutines - pattern: "Goroutines: X"
	goroutines := 0
	if match := regexp.MustCompile(`Goroutines:\s+(\d+)`).FindStringSubmatch(outputStr); len(match) > 1 {
		if g, err := strconv.Atoi(match[1]); err == nil {
			goroutines = g
			fmt.Printf("DEBUG: Scanner reported goroutines: %d\n", goroutines)
		}
	} else {
		fmt.Printf("DEBUG: No 'Goroutines' pattern found\n")
	}

	// Extract total time - pattern: "Total time: X.XXXs"
	scannerTime := 0.0
	if match := regexp.MustCompile(`Total time:\s+([0-9.]+)s`).FindStringSubmatch(outputStr); len(match) > 1 {
		if t, err := strconv.ParseFloat(match[1], 64); err == nil {
			scannerTime = t
			fmt.Printf("DEBUG: Scanner reported time: %.3f seconds\n", scannerTime)
		}
	} else {
		fmt.Printf("DEBUG: No 'Total time' pattern found\n")
	}

	return memoryUsage, goroutines, scannerTime
}

func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%.0fns", float64(d.Nanoseconds()))
	} else if d < time.Millisecond {
		return fmt.Sprintf("%.2fμs", float64(d.Nanoseconds())/1000)
	} else if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
	} else {
		return fmt.Sprintf("%.3fs", d.Seconds())
	}
}

func generateSummary(results []ScanResult) TestSummary {
	if len(results) == 0 {
		return TestSummary{}
	}

	var totalExecTime float64
	var totalVulns, successCount int
	var totalDependencyVulns, totalCodeVulns int
	var totalMemoryUsage float64
	var totalGoroutines int

	for _, result := range results {
		totalExecTime += result.ExecTime
		totalVulns += result.VulnCount
		totalDependencyVulns += result.DependencyVulns
		totalCodeVulns += result.CodeVulns
		totalMemoryUsage += result.MemoryUsage
		totalGoroutines += result.Goroutines
		if result.ScanSuccess {
			successCount++
		}
	}

	count := float64(len(results))

	return TestSummary{
		TotalProjects:      len(results),
		AverageExecTime:    totalExecTime / count,
		TotalVulnsFound:    totalVulns,
		AvgVulnsPerProject: float64(totalVulns) / count,
		SuccessRate:        (float64(successCount) / count) * 100,
		AvgDependencyVulns: float64(totalDependencyVulns) / count,
		AvgCodeVulns:       float64(totalCodeVulns) / count,
		AvgMemoryUsage:     totalMemoryUsage / count,
		AvgGoroutines:      float64(totalGoroutines) / count,
	}
}

func saveIntermediateResults(results []ScanResult, completedCount int) {
	filename := fmt.Sprintf("./intermediate_results_%d.json", completedCount)
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Warning: Could not save intermediate results: %v\n", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(results)

	fmt.Printf("Intermediate results saved to %s\n", filename)
}

func saveResults(results []ScanResult, summary TestSummary) {
	// Save detailed results
	detailedFile, err := os.Create("./detailed_scan_results.json")
	if err != nil {
		fmt.Printf("Error creating detailed results file: %v\n", err)
		return
	}
	defer detailedFile.Close()

	encoder := json.NewEncoder(detailedFile)
	encoder.SetIndent("", "  ")
	encoder.Encode(results)

	// Save summary
	summaryFile, err := os.Create("./scan_summary.json")
	if err != nil {
		fmt.Printf("Error creating summary file: %v\n", err)
		return
	}
	defer summaryFile.Close()

	summaryEncoder := json.NewEncoder(summaryFile)
	summaryEncoder.SetIndent("", "  ")
	summaryEncoder.Encode(summary)

	// Save CSV for easy analysis
	csvFile, err := os.Create("./scan_results.csv")
	if err == nil {
		defer csvFile.Close()
		writeCSVResults(csvFile, results)
	}

	// Save category-based analysis
	saveCategoryAnalysis(results)

	fmt.Println("\nResults saved to:")
	fmt.Println("- detailed_scan_results.json (complete data)")
	fmt.Println("- scan_summary.json (summary statistics)")
	fmt.Println("- scan_results.csv (spreadsheet format)")
	fmt.Println("- category_analysis.json (analysis by project type)")
}

func saveCategoryAnalysis(results []ScanResult) {
	categoryStats := make(map[string]struct {
		Count              int     `json:"count"`
		AvgVulns           float64 `json:"avg_vulnerabilities"`
		AvgExecTime        float64 `json:"avg_execution_time"`
		SuccessRate        float64 `json:"success_rate"`
		TotalVulns         int     `json:"total_vulnerabilities"`
		AvgDependencyVulns float64 `json:"avg_dependency_vulns"`
		AvgCodeVulns       float64 `json:"avg_code_vulns"`
	})

	for _, result := range results {
		stats := categoryStats[result.ProjectType]
		stats.Count++
		stats.TotalVulns += result.VulnCount
		stats.AvgExecTime += result.ExecTime
		stats.AvgDependencyVulns += float64(result.DependencyVulns)
		stats.AvgCodeVulns += float64(result.CodeVulns)
		if result.ScanSuccess {
			stats.SuccessRate++
		}
		categoryStats[result.ProjectType] = stats
	}

	// Calculate averages
	for category, stats := range categoryStats {
		if stats.Count > 0 {
			stats.AvgVulns = float64(stats.TotalVulns) / float64(stats.Count)
			stats.AvgExecTime /= float64(stats.Count)
			stats.AvgDependencyVulns /= float64(stats.Count)
			stats.AvgCodeVulns /= float64(stats.Count)
			stats.SuccessRate = (stats.SuccessRate / float64(stats.Count)) * 100
			categoryStats[category] = stats
		}
	}

	file, err := os.Create("./category_analysis.json")
	if err != nil {
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(categoryStats)
}

func writeCSVResults(file *os.File, results []ScanResult) {
	fmt.Fprintf(file, "Project,Type,Repo URL,Total Vulnerabilities,")
	fmt.Fprintf(file, "Dependency Vulns,Code Vulns,Database Exposures,Event Handler Issues,")
	fmt.Fprintf(file, "Packages Analyzed,Vulnerable Packages,Dev Packages Analyzed,Vulnerable Dev Packages,")
	fmt.Fprintf(file, "Execution Time (s),Memory Usage (MB),Goroutines,")
	fmt.Fprintf(file, "Scan Success,Report Generated,Formatted Duration\n")

	for _, result := range results {
		fmt.Fprintf(file, "%s,%s,%s,%d,",
			result.Project, result.ProjectType, result.RepoURL, result.VulnCount)
		fmt.Fprintf(file, "%d,%d,%d,%d,",
			result.DependencyVulns, result.CodeVulns, result.DatabaseExposures, result.EventHandlerIssues)
		fmt.Fprintf(file, "%d,%d,%d,%d,",
			result.PackagesAnalyzed, result.VulnerablePackages, result.DevPackagesAnalyzed, result.VulnDevPackages)
		fmt.Fprintf(file, "%.2f,%.2f,%d,",
			result.ExecTime, result.MemoryUsage, result.Goroutines)
		fmt.Fprintf(file, "%t,%t,%s\n",
			result.ScanSuccess, result.ReportGenerated, result.FormattedDuration)
	}
}

func printScanSummary(result ScanResult) {
	fmt.Printf("=== %s Results ===\n", result.Project)
	fmt.Printf("Repository: %s\n", result.RepoURL)
	fmt.Printf("Total Vulnerabilities: %d\n", result.VulnCount)
	fmt.Printf("  • Dependency vulnerabilities: %d\n", result.DependencyVulns)
	fmt.Printf("  • Code vulnerabilities: %d (DB exposures: %d, Event handlers: %d)\n",
		result.CodeVulns, result.DatabaseExposures, result.EventHandlerIssues)
	fmt.Printf("Packages: %d analyzed, %d vulnerable (+ %d dev packages, %d vulnerable)\n",
		result.PackagesAnalyzed, result.VulnerablePackages, result.DevPackagesAnalyzed, result.VulnDevPackages)
	fmt.Printf("Time: %s (%.2f sec) | Memory: %.2f MB | Goroutines: %d\n",
		result.FormattedDuration, result.ExecTime, result.MemoryUsage, result.Goroutines)
	fmt.Printf("Success: Scan=%t, Report=%t\n", result.ScanSuccess, result.ReportGenerated)
}

func printFinalSummary(summary TestSummary) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("COMPREHENSIVE EVALUATION SUMMARY - REPOSITORY ANALYSIS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Projects Tested: %d\n", summary.TotalProjects)
	fmt.Printf("Success Rate: %.1f%%\n", summary.SuccessRate)
	fmt.Printf("Average Execution Time: %.2f seconds\n", summary.AverageExecTime)
	fmt.Printf("Average Memory Usage: %.2f MB\n", summary.AvgMemoryUsage)
	fmt.Printf("Average Goroutines: %.1f\n", summary.AvgGoroutines)
	fmt.Printf("Total Vulnerabilities Found: %d\n", summary.TotalVulnsFound)
	fmt.Printf("Average Vulnerabilities per Project: %.1f\n", summary.AvgVulnsPerProject)
	fmt.Printf("Average Dependency Vulnerabilities: %.1f\n", summary.AvgDependencyVulns)
	fmt.Printf("Average Code Vulnerabilities: %.1f\n", summary.AvgCodeVulns)
	fmt.Println("\n📊 Check category_analysis.json for detailed breakdowns by project type")
	fmt.Println("📈 Use scan_results.csv for creating charts and graphs")
	fmt.Println("📋 Review detailed_scan_results.json for complete raw data")
}
