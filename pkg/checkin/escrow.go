package checkin

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/grahamgilbert/crypt/pkg/pref"
	"github.com/grahamgilbert/crypt/pkg/utils"
	"github.com/groob/plist"
	"github.com/pkg/errors"
)

type CryptData struct {
	SerialNumber string    `plist:"SerialNumber"`
	RecoveryKey  string    `plist:"RecoveryKey"`
	EnabledUser  string    `plist:"EnabledUser"`
	LastRun      time.Time `plist:"last_run"`
}

// RunEscrow manages the process of getting a FileVault recovery key and executing sendemail.sh
// Parameters:
//   - r: Runner interface for executing system commands
//   - p: PrefInterface for accessing configuration preferences
//
// Returns:
//   - error: Any error encountered during the escrow process
func RunEscrow(r utils.Runner, p pref.PrefInterface) error {
	// Get preferences
	useKeychain, err := p.GetBool("StoreRecoveryKeyInKeychain")
	if err != nil {
		return errors.Wrap(err, "failed to get StoreRecoveryKeyInKeychain preference")
	}

	plistPath, err := p.GetString("OutputPath")
	if err != nil {
		return errors.Wrap(err, "failed to get output path")
	}

	var cryptData CryptData

	if useKeychain {
		log.Println("Configured to use keychain for recovery key storage.")
		recoveryKey, err := utils.GetSecret()
		if err != nil {
			return errors.Wrap(err, "failed to get recovery key from keychain")
		}

		// create our cryptData from current system information
		cryptData, err = buildCryptData(r)
		if err != nil {
			return errors.Wrap(err, "failed to build crypt data")
		}
		cryptData.RecoveryKey = recoveryKey
	} else {
		// Not using keychain, gather the cryptData from the plist on disk
		if _, err := os.Stat(plistPath); os.IsNotExist(err) {
			return nil
		} else if err != nil {
			return errors.Wrap(err, "failed to check if plist exists")
		}

		cryptData, err = parsePlist(plistPath)
		if err != nil {
			return errors.Wrap(err, "failed to parse plist")
		}
	}

	// Execute sendemail.sh with the recovery key data
	if err := sendEmail(cryptData, r); err != nil {
		return errors.Wrap(err, "failed to send email")
	}

	log.Println("Email sent successfully.")
	return nil
}

// buildCryptData constructs a CryptData structure with current system information.
// Parameters:
//   - r: Runner interface for executing system commands
//
// Returns:
//   - CryptData: Populated structure with system information
//   - error: Any error encountered during data collection
func buildCryptData(r utils.Runner) (CryptData, error) {
	var cryptData CryptData
	var err error

	// Get serial number
	cryptData.SerialNumber = utils.GetSerial()

	// Get enabled user
	cryptData.EnabledUser, err = utils.GetConsoleUser()
	if err != nil {
		return CryptData{}, errors.Wrap(err, "failed to get enabled user")
	}

	return cryptData, nil
}

// parsePlist reads and unmarshals a property list file into a CryptData structure.
// Parameters:
//   - plistPath: String path to the plist file
//
// Returns:
//   - CryptData: Unmarshaled data structure
//   - error: Any error encountered during parsing
func parsePlist(plistPath string) (CryptData, error) {
	var cryptData CryptData
	plistBytes, err := os.ReadFile(plistPath)
	if err != nil {
		return cryptData, errors.Wrap(err, "failed to read plist file")
	}

	err = plist.Unmarshal(plistBytes, &cryptData)
	if err != nil {
		return cryptData, errors.Wrap(err, "failed to unmarshal plist")
	}

	return cryptData, nil
}

// sendEmail executes the sendemail.sh script with recovery key data
// Parameters:
//   - cryptData: CryptData containing the information to be sent
//   - runner: Runner interface for executing system commands
//
// Returns:
//   - error: Any error encountered during execution
func sendEmail(cryptData CryptData, runner utils.Runner) error {
	log.Println("Executing sendemail.sh script...")

	computerName, err := utils.GetComputerName(runner)
	if err != nil {
		return errors.Wrap(err, "failed to get computer name")
	}

	// Execute sendemail.sh with data as arguments
	scriptPath := "./sendemail.sh"

	// Check if script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return errors.New("sendemail.sh script not found in current directory")
	}

	// Execute the script with data as arguments
	output, err := runner.Runner.RunCmd(
		scriptPath,
		cryptData.SerialNumber,
		cryptData.RecoveryKey,
		cryptData.EnabledUser,
		computerName,
	)
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("failed to execute sendemail.sh: %s", output))
	}

	log.Printf("Script output: %s", output)
	return nil
}
