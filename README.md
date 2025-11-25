# bluecollarCore

`bluecollarCore` is a monitoring and control system for a cryptocurrency miner and battery management system (BMS). It is written in Go and exposes metrics for Prometheus.

## Description

This acts as a central API to receive data from the serial receiver and send data to the webGUI,
it also exposes data as Prometheus metrics.
It also includes a control loop to manage the miner's operation based on battery voltage,
providing autonomous operation to prevent battery depletion.

Core functionalities:

- Monitoring miner statistics (hashrate, temperature, etc.).
- Monitoring BMS data (voltage, current, etc.).
- Exposing all metrics via a `/metrics` endpoint for Prometheus.
- Simple voltage-based control for the miner.
- A socket server for additional communication and control.

## Getting Started

### Installation

1. Clone the repository:

   ```sh
   git clone https://github.com/your-username/bluecollarCore.git
   cd bluecollarCore
   ```

2. Install dependencies:

   ```sh
   go mod tidy
   ```

3. Compile:

   ```sh
   go build -o ~/juakaliCore
   ```

### Systemd Serivce

1. Create and edit service file:

   ```sh
   sudo nano /etc/systemd/system/juakaliCore.service
   ```

2. Add the following to the file:

   ```sh
   [Unit]
   Description=Jua kali core service
   After=network.target

   [Service]
   ExecStart=/home/{USER_NAME}/juakaliCore
   Type=simple
   Restart=on-failure
   RestartSec=5s

   [Install]
   WantedBy=multi-user.target
   ```

3. Enable and start the service:

   ```sh
   sudo systemctl daemon-reload
   sudo systemctl enable juakaliCore
   sudo systemctl start juakaliCore
   ```

4. Check if the service is running:

   ```sh
   sudo systemctl status juakaliCore
   ```

### Operation

The application will start the following services:

- A Prometheus metrics server on port `2112`.
- A control loop for the miner.
- A socket server for communication.

You can access the metrics at `http://localhost:2112/metrics`.

```

```

