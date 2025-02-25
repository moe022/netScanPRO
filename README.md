# NetScanPRO (netscan_app)

NetScanPRO is a GUI-based network scanning tool built with Go and the Fyne framework. It provides an intuitive interface for running various network scans using Nmap or Sandmap.

## Features
- **Graphical Interface:** User-friendly GUI built with Fyne.
- **Command Execution:** Supports running network scans via Nmap/Sandmap.
- **Options Table:** Dynamically updates options based on selected scan commands.
- **Real Terminal Interface:** Integrated terminal display for real-time command execution.
- **Firebase Authentication:** Supports user sign-in and sign-up.

## Installation
### Prerequisites
- Go (latest version)
- GoLand IDE (or an alternative Go-supported IDE)
- Fyne framework (`go get fyne.io/fyne/v2`)
- Nmap/Sandmap installed on the system

### Setup
1. Clone the repository:
   ```sh
   git clone https://github.com/yourusername/netscan_app.git
   cd netscan_app
   ```
2. Install dependencies:
   ```sh
   go mod tidy
   ```
3. Run the application:
   ```sh
   go run main.go
   ```

## File Structure
```
- netscan_app/
  - main.go            # Handles GUI and authentication
  - commands.go        # Defines scanning commands
  - options.go         # Manages scan options and descriptions
  - scan_display.go    # Controls the table-based option display
  - cli_simulation.go  # Implements the real-time terminal interface
  - Dockerfile         # (If applicable, for containerized deployment)
```

## Usage
1. Launch NetScanPRO.
2. Sign in or sign up using Firebase authentication.
3. Select a scan type (e.g., Port Scan, Network Scan).
4. Adjust scan options using the dynamically generated table.
5. Run the scan and view results in the integrated terminal.

## Contributing
1. Fork the repository.
2. Create a new branch (`feature-branch`).
3. Commit your changes.
4. Push to your fork and create a pull request.

## License
This project is licensed under the MIT License.

## Contact
For support or inquiries, contact [your email or GitHub link].

