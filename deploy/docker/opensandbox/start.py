"""Resolve this Compose project's bridge addresses before starting OpenSandbox."""
import os
from ipaddress import IPv4Address
from pathlib import Path

import docker

if len(os.environ["OPENSANDBOX_SERVER_API_KEY"].strip()) < 32:
    raise SystemExit("Set AGENT_SANDBOX_KEY in .env (openssl rand -hex 32)")

client = docker.from_env()
if "runsc" not in client.info()["Runtimes"]:
    raise SystemExit("Docker runtime runsc is required for OpenSandbox")

execd = "opensandbox/execd:release-1.3.0"
client.images.get(execd)
client.images.get(os.environ["AGENT_SANDBOX_IMAGE"])
networks = client.containers.get(os.uname().nodename).attrs["NetworkSettings"]["Networks"]
control = networks[os.environ["CONTROL_NETWORK"]]
jobs = os.environ["JOB_NETWORK"]
bridge = client.networks.get(os.environ["CONTROL_NETWORK"]).attrs
if jobs not in networks or not bridge["Internal"]:
    raise SystemExit("Invalid OpenSandbox network configuration")

# Internal networks have no default route in the container.
gateway = IPv4Address(bridge["IPAM"]["Config"][0]["Gateway"])
if not gateway.is_private or gateway.is_unspecified or not control["IPAddress"]:
    raise SystemExit("A private control bridge with an IPv4 gateway is required")

# The Go SDK connects to execd directly. Publish ephemeral ports only on
# the private bridge gateway, never on every interface of the Docker host.
config = Path("/tmp/opensandbox.toml")
config.write_text(f"""
[server]
host = "{control['IPAddress']}"
port = 8080
eip = "{gateway}"
max_sandbox_timeout_seconds = 120

[runtime]
type = "docker"
execd_image = "{execd}"

[secure_runtime]
type = "gvisor"
docker_runtime = "runsc"

[docker]
network_mode = "{jobs}"
publish_host = "{gateway}"
no_new_privileges = true
pids_limit = 128

[storage]
allowed_host_paths = []
""")
os.execvp("opensandbox-server", ["opensandbox-server", "--config", str(config)])
