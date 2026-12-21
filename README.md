# Tasmota Prometheus Exporter

[![Test](https://github.com/hexa2k9/tasmota-exporter/actions/workflows/test.yml/badge.svg)](https://github.com/hexa2k9/tasmota-exporter/actions/workflows/test.yml)
[![Docker](https://github.com/hexa2k9/tasmota-exporter/actions/workflows/docker-publish.yml/badge.svg)](https://github.com/hexa2k9/tasmota-exporter/pkgs/container/tasmota-exporter)

A Prometheus exporter for [Tasmota-enabled](https://tasmota.github.io/docs) devices.
It subscribes to the topics `tele/+/+` and `stat/+/+` to which Tasmota devices send their updates.

![Grafana dashboard](grafana/dashboard.png)

Grafana dashboard is [available here](grafana/dashboard.json) on the GitHub repository.

## Prerequisites

* [Go](https://go.dev/doc/)

## Installation

### Build from the source code

You can pull the latest version of the source code and build it using the command line:

```bash
go mod download
go build -o tasmota-exporter ./cmd
chmod +x tasmota-exporter
```

Before running the application, you have to define the following environment variables:

```yaml
MQTT_HOSTNAME: #optional. default is localhost
MQTT_PORT: #optional. default is 1883
MQTT_USERNAME: #optional. default is empty
MQTT_PASSWORD: #optional. default is empty
MQTT_CLIENT_ID: #optional. default is prometheus_tasmota_exporter
MQTT_TLS: #optional. default is false. Set to true to connect via TLS (ssl://), verified against the system CA certificates
MQTT_TOPICS: #optional. default is "tele/+/+, stat/+/+". If you are using deeper topics, you can set as "tele/#, stat/#"
PROMETHEUS_EXPORTER_PORT: #optional. Default is 9092. This is listening port.
REMOVE_WHEN_INACTIVE_MINUTES: #optional. Default is 1. If the device is inactive for more than 1 minute, it will be removed from the list of active devices
STATUS_UPDATE_SECONDS: #optional. Default is 5. This is how often a status update (Status 0) will be requested from every online device
LOG_LEVEL: #optional. default is info. Severity level for log output. Possible values: debug, info, warn, error
```

You could also put the variables in a .env file and do the following:
```
source .env
export $(cut -d= -f1 .env)
```

Then run it using:
```bash
./tasmota-exporter
```


### Using Docker

The exporter is also available as a multi-arch (amd64, arm64) [Docker image](https://github.com/hexa2k9/tasmota-exporter/pkgs/container/tasmota-exporter).
You can run it using the following example and pass configuration environment variables:

```bash
docker run \
  -e 'MQTT_HOSTNAME=192.168.1.10' \
  -e 'MQTT_PORT=1883' \
  -e 'MQTT_USERNAME=user' \
  -e 'MQTT_PASSWORD=password' \
  -e 'PROMETHEUS_EXPORTER_PORT=9092' \
  -p 9092:9092 \
  --restart unless-stopped \
  --name tasmota-exporter \
  ghcr.io/hexa2k9/tasmota-exporter:latest
```

### Using docker-compose

You can run it using docker-compose and the [template](compose/docker-compose.yml):

```yaml
services:
  tasmota-exporter:
    image: ghcr.io/hexa2k9/tasmota-exporter:latest
    environment:
      MQTT_HOSTNAME: 192.168.1.10
      MQTT_PORT: 1883
      MQTT_USERNAME: user
      MQTT_PASSWORD: password
      PROMETHEUS_EXPORTER_PORT: 9092
    ports:
      - '9092:9092'
    restart: unless-stopped
```

```bash
#run in the background
docker-compose up -d
#update to the latest version and restart
docker-compose pull
docker-compose restart
```

Once the exporter is running, you also have to update your `prometheus.yml` configuration to let it scrape the exporter:

```yaml
scrape_configs:
  - job_name:       'tasmota'
    scrape_interval: 5s
    static_configs:
      - targets: ['metrics.home:9092']
```

**!** ***Note:*** _Available metrics may vary by device_.

## Metrics

Devices are discovered from `tele/<device>/...` messages. Every `STATUS_UPDATE_SECONDS` the exporter sends
`cmnd/<device>/Status0` to each online device. All messages of a device (`tele/` and `stat/`) are merged, and
a device is exported once its Status 0 answer (topic, hostname, IP address, device name) has arrived.

Every numeric JSON value becomes a gauge named `tasmota_<flattened_snake_case_path>`, for example
`StatusSTS.Wifi.Signal` → `tasmota_status_sts_wifi_signal` and `tele/<device>/SENSOR` `ENERGY.Power` →
`tasmota_energy_power`. All metrics carry the labels `source` (device topic), `status_topic`,
`status_net_hostname`, `status_net_ip_address` and `status_device_name`.

- `ON`/`OFF` strings and booleans are exported as `1`/`0` (e.g. `tasmota_power`, `tasmota_status_sts_power1`).
- Arrays (devices with several channels such as the Shelly 2.5, e.g. `"Power": [6, 0]`) get a `channel` label
  (`1`, `2`, ...). If any device reports a value as array, the single value of other devices is exported
  as `channel="1"`, so every metric has the same labels.
- `Status.Power`, which Tasmota reports as a binary string since 14.x (`"Power": "01"`, rightmost digit is
  relay 1), is exported as `tasmota_status_power` with one `channel` per relay.
- `tasmota_info` (value `1`) carries the labels `version`, `hardware` and `restart_reason`.
- `tasmota_online` is `1`/`0` from the device's `tele/<device>/LWT` (`Online`/`Offline`).
- `tasmota_exporter_mqtt_connected` is `1` while the exporter is connected to the broker.

Devices that send nothing for `REMOVE_WHEN_INACTIVE_MINUTES` are removed. The exporter reconnects to the broker
on its own and subscribes again after every reconnect.

Endpoints: `/metrics`, `/healthz`.
