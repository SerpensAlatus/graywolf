# Installation and Configuration

## Requirements

A working Graywolf installation is recommended.

This extension modifies the Graywolf source tree.
It is not a standalone executable plugin.

Keep the existing compatible Graywolf modem
and hardware configuration.

Install the Go and Node.js toolchains required
by the checked-out Graywolf source version.

## Build

From the repository root:

    cd web
    npm ci
    npm run build
    cd ..
    go test ./pkg/dwd ./pkg/dwdtx
    go build -o graywolf-dwd ./cmd/graywolf

The web frontend is embedded in the Go binary.

## Deployment

Back up the existing Graywolf executable,
configuration database and runtime state.

Stop the Graywolf service before replacing
its executable.

The actual executable and service paths
depend on the installation.

Do not overwrite a working installation
without a tested rollback procedure.

## Configuration

Open DWD Weather Alerts in Graywolf settings.

Select the warning region, polling interval,
minimum warning level and display options.

Keep TX mode disabled during initial testing.

## RF Transmission

RF requires explicit environment configuration:

    GRAYWOLF_DWD_RF_ARMED=1
    GRAYWOLF_DWD_SOURCE=YOURCALL-SSID

Use your own licensed amateur radio callsign.

Configure the correct RF channel and appropriate
digipeater path for your local network.

Do not copy another station's RF configuration.

Start in receive-only mode and verify the
displayed warnings before enabling RF.

## Persistent Data

The archive is created automatically inside
the Graywolf configuration database.

The existing DWD lifecycle JSON files must
remain writable by the Graywolf service user.

Back up the database regularly.

## Verification

Check the service journal for:

- DWD SQLite archive initialized
- DWD legacy history imported
- DWD weather alert worker starting
- DWD worker cycle

Open the dashboard and DWD History page.

Verify APRS reception independently before
relying on transmission status.
