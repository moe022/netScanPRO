/*
package main

import (

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

)

var optionLabel *widget.Label
var descriptionLabel *widget.Label

	func CreateOptionsContainer() *fyne.Container {
		optionLabel = widget.NewLabel("Select a command to see options.")
		descriptionLabel = widget.NewLabel("Description of the selected command will appear here.")

		return container.NewVBox(
			optionLabel,
			descriptionLabel,
		)
	}

	func UpdateOptions(command string) {
		switch command {
		case "port_scan":
			optionLabel.SetText("Options for Port Scan:\n- TCP Connect\n- UDP Scan\n- SCTP Scan")
			descriptionLabel.SetText("Description: Scans for open ports.")
		case "nse_remote-access":
			optionLabel.SetText("Options for Remote Access:\n- RDP Encryption\n- SSH Auth Methods")
			descriptionLabel.SetText("Description: Checks vulnerabilities in remote access services.")
		// Continue for other commands
		default:
			optionLabel.SetText("Unknown command.")
			descriptionLabel.SetText("")
		}
	}
*/
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var optionLabel *widget.Label
var descriptionLabel *widget.Label
var optionList *widget.List
var currentOptions []string
var optionDescriptions map[string]string

// CreateOptionsContainer sets up the container for options and descriptions.
func CreateOptionsContainer() *fyne.Container {
	optionLabel = widget.NewLabel("Select a command to see options.")
	descriptionLabel = widget.NewLabel("Description will appear here.")
	optionList = widget.NewList(
		func() int { return len(currentOptions) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(currentOptions[id])
		},
	)

	// Handle selection event for options
	optionList.OnSelected = func(id widget.ListItemID) {
		option := currentOptions[id]
		description, exists := optionDescriptions[option]
		if exists {
			descriptionLabel.SetText(description)
		} else {
			descriptionLabel.SetText("No description available.")
		}
	}

	// Container with a larger scrollable area for options
	optionListContainer := container.NewVScroll(optionList)
	optionListContainer.SetMinSize(fyne.NewSize(300, 400))

	return container.NewVBox(
		optionLabel,
		optionListContainer,
		descriptionLabel,
	)
}

// UpdateOptions updates the list of options and descriptions based on the selected command.
func UpdateOptions(command string) {
	// Map of command options with descriptions
	options := map[string][]string{
		"port_scan":         {"tcp_conn", "udp_scan", "sctp_scan", "null_scan", "fin_scan", "xmas_scan", "tcp_ack_scan"},
		"nse_remote-access": {"ssh-run", "ssh-auth-methods", "sshv1", "ssh-hostkey", "telnet-encryption", "telnet-ntlm-info", "realvnc-auth-bypass", "telnet-brute"},
		"nse_ssl":           {"rsa-vuln-roca", "ssl-cert", "ssl-enum-ciphers", "ssl-heartbleed", "ssl-poodle", "sslv2-drown", "tls-alpn", "tls-ticketbleed"},
		"nse_Http-Services": {"http-apache-server-status", "http-aspnet-debug", "http-bigip-cookie", "http-drupal-enum", "http-php-version", "http-robots", "http-wordpress-brute"},
		"os detection":      {"os_detection", "os_limit", "guess_aggressive", "max_detect", "os_intense", "os_fingerprint"},
		"nse_databases":     {"couchdb-databases", "membase-brute", "mongodb-info", "ms-sql-brute", "mysql-audit", "mysql-query", "pgsql-brute"},
		"nse_http-cve":      {"http-vuln-cve2006-3392", "http-vuln-cve2009-3960", "http-vuln-cve2011-3368", "http-vuln-cve2013-0156", "http-vuln-cve2014-2126"},
		"nse_vuln-scanners": {"nessus-brute", "nexpose-brute", "omp2-enum-targets", "openvas-otp-brute", "shodan-api"},
		"host_discovery":    {"list_scan", "ping_scan", "no_port_scan", "tcp_syn_ping", "udp_ping", "icmp_ping-1"},
	}

	// Descriptions for each option
	optionDescriptions = map[string]string{
		// port_scan options
		"tcp_conn":     "Performs a TCP connection scan, identifying open ports via a full handshake.",
		"udp_scan":     "Scans for open UDP ports without requiring a full handshake, though it's less reliable.",
		"sctp_scan":    "Detects open SCTP (Stream Control Transmission Protocol) ports, similar to TCP scanning.",
		"null_scan":    "Sends packets without any flags to detect closed ports by receiving RST responses.",
		"fin_scan":     "Sends packets with the FIN flag to identify open or closed ports based on responses.",
		"xmas_scan":    "Uses the FIN, PSH, and URG flags to detect open ports on systems that respond to such scans.",
		"tcp_ack_scan": "Uses ACK packets to check firewall rules, determining if ports are filtered or unfiltered.",

		// nse_remote-access options
		"ssh-run":             "Uses SSH to enable OS detection, gathering information based on the SSH protocol.",
		"ssh-auth-methods":    "Attempts to enumerate supported SSH authentication methods on the target system.",
		"sshv1":               "Identifies if SSH version 1 is supported on the target system, which is generally considered insecure.",
		"ssh-hostkey":         "Retrieves the SSH host key for the target, aiding in identification and trust verification.",
		"telnet-encryption":   "Attempts to detect if Telnet encryption is supported, providing security insights.",
		"telnet-ntlm-info":    "Gathers NTLM information from Telnet for analysis, useful for Windows systems.",
		"realvnc-auth-bypass": "Tests for authentication bypass vulnerabilities in RealVNC servers.",
		"telnet-brute":        "Performs brute-force attacks against Telnet services to identify valid login credentials.",

		// nse_ssl options
		"rsa-vuln-roca":    "Checks for RSA keys vulnerable to the ROCA vulnerability, a known security flaw.",
		"ssl-cert":         "Retrieves the SSL certificate of the target, useful for checking expiration and trust.",
		"ssl-enum-ciphers": "Enumerates supported SSL/TLS ciphers to identify weak or deprecated ciphers.",
		"ssl-heartbleed":   "Tests for the Heartbleed vulnerability in SSL/TLS implementations, which leaks memory.",
		"ssl-poodle":       "Checks for the POODLE vulnerability in SSLv3, which allows padding oracle attacks.",
		"sslv2-drown":      "Tests for DROWN vulnerability, which affects servers with SSLv2 enabled.",
		"tls-alpn":         "Lists Application-Layer Protocol Negotiation (ALPN) supported protocols for TLS.",
		"tls-ticketbleed":  "Tests for the Ticketbleed vulnerability, which affects TLS session tickets handling.",

		// nse_Http-Services options
		"http-apache-server-status": "Retrieves the Apache server status page, providing details about server load.",
		"http-aspnet-debug":         "Checks if ASP.NET debugging is enabled, which can expose sensitive information.",
		"http-bigip-cookie":         "Analyzes BigIP cookies, which may reveal internal IP addresses.",
		"http-drupal-enum":          "Enumerates installed modules on a Drupal installation, useful for vulnerability assessment.",
		"http-php-version":          "Attempts to retrieve the PHP version on the target, useful for version-based vulnerabilities.",
		"http-robots":               "Retrieves the contents of robots.txt, which can contain hidden paths.",
		"http-wordpress-brute":      "Performs brute-force attacks against WordPress logins, attempting to find valid credentials.",

		// os detection options
		"os_detection":     "Performs OS detection to identify the target operating system.",
		"os_limit":         "Limits OS detection to a single probe to save time during the scan.",
		"guess_aggressive": "Uses aggressive techniques to improve OS detection accuracy.",
		"max_detect":       "Sets the maximum number of OS detection attempts for optimization.",
		"os_intense":       "Performs intensive OS detection with additional probes and analysis.",
		"os_fingerprint":   "Uses OS fingerprinting to identify the operating system with high accuracy.",

		// nse_databases options
		"couchdb-databases": "Lists CouchDB databases available on the target server.",
		"membase-brute":     "Attempts brute-force attacks on Membase/Couchbase servers for authentication.",
		"mongodb-info":      "Gathers MongoDB server information, including version and configuration details.",
		"ms-sql-brute":      "Performs brute-force attacks on Microsoft SQL Server to identify valid logins.",
		"mysql-audit":       "Audits MySQL configuration for security weaknesses.",
		"mysql-query":       "Executes predefined MySQL queries, useful for data extraction or verification.",
		"pgsql-brute":       "Performs brute-force attacks against PostgreSQL to identify valid credentials.",

		// nse_http-cve options
		"http-vuln-cve2006-3392": "Tests for a specific vulnerability affecting certain HTTP implementations (CVE-2006-3392).",
		"http-vuln-cve2009-3960": "Tests for CVE-2009-3960, a vulnerability in some HTTP servers.",
		"http-vuln-cve2011-3368": "Checks for CVE-2011-3368, a vulnerability that could allow request smuggling attacks.",
		"http-vuln-cve2013-0156": "Tests for CVE-2013-0156, a known vulnerability affecting certain HTTP servers.",
		"http-vuln-cve2014-2126": "Checks for CVE-2014-2126, a security flaw in some HTTP server configurations.",

		// nse_vuln-scanners options
		"nessus-brute":      "Performs brute-force attacks on Nessus servers to identify valid credentials.",
		"nexpose-brute":     "Attempts brute-force attacks on Nexpose security scanning services.",
		"omp2-enum-targets": "Enumerates targets managed by OpenVAS (OMP 2.0), a vulnerability scanner.",
		"openvas-otp-brute": "Performs brute-force attacks on OpenVAS OTP services for authentication.",
		"shodan-api":        "Interacts with the Shodan API to retrieve information on a target IP.",

		// host_discovery options
		"list_scan":    "Performs a list scan to discover hosts without sending packets to each host.",
		"ping_scan":    "Uses ICMP ping requests to discover active hosts on the network.",
		"no_port_scan": "Skips port scanning, focusing only on host discovery.",
		"tcp_syn_ping": "Uses TCP SYN packets for host discovery, often stealthier than full scans.",
		"udp_ping":     "Sends UDP packets to discover hosts that respond to specific services.",
		"icmp_ping-1":  "Uses ICMP echo requests to discover active hosts on the network.",
	}
	optionLabel.SetText("Options for " + command + ":")
	if optionsForCommand, found := options[command]; found {
		currentOptions = optionsForCommand
		optionList.Refresh() // Refresh the list to display new options
		descriptionLabel.SetText("Select an option for detailed description.")
	} else {
		currentOptions = []string{}
		optionList.Refresh()
		descriptionLabel.SetText("No options available for this command.")
	}
}

// CreateIPInputField generates the input field for the target IP address.
func CreateIPInputField() *widget.Entry {
	ipInput := widget.NewEntry()
	ipInput.SetPlaceHolder("Enter Target IP Address:")
	return ipInput

}
