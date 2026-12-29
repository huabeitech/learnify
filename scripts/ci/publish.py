"""Upload tested native images and promote a complete pair of architectures."""
import hashlib
import json
import os
import re
import subprocess
import sys
import time

env = os.environ
sha = env["GITHUB_SHA"]
run = env["GITHUB_RUN_ID"]
architectures = ("amd64", "arm64")
tools = ["docker", "buildx", "imagetools"]


def inspect(image):
    result = subprocess.run(tools + ["inspect", "--raw", image], capture_output=True, text=True)
    if result.returncode == 0:
        return json.loads(result.stdout)
    if "not found" in result.stderr.lower() or "manifest unknown" in result.stderr.lower():
        return None
    sys.exit(result.stderr)


def config(ref):
    raw = subprocess.check_output(tools + ["inspect", "--format", "{{json .Image}}", ref])
    return json.loads(raw)


def stable(version):
    if re.fullmatch(r"(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)", version):
        return tuple(map(int, version.split(".")))
    return None


def tags(image):
    yield "sha-" + sha[:12]
    if env["GITHUB_REF_TYPE"] != "tag":
        if env["GITHUB_REF"] == "refs/heads/main":
            yield "edge"
        return
    version = env["GITHUB_REF_NAME"].removeprefix("v")
    if not stable(version.split("-")[0]) or not re.fullmatch(r"\d+\.\d+\.\d+(-(alpha|beta|rc)\.\d+)?", version):
        sys.exit("Expected vX.Y.Z or vX.Y.Z-rc.N")
    if inspect(f"{image}:{version}") is not None:
        sys.exit(f"Refusing to replace {image}:{version}")
    yield version
    if stable(version):
        major, minor, _ = version.split(".")
        for alias in (major + "." + minor, major, "latest"):
            current = inspect(f"{image}:{alias}")
            if current is None:
                yield alias
            else:
                digest = current["manifests"][0]["digest"]
                previous = config(f"{image}@{digest}")["config"]["Labels"]["org.opencontainers.image.version"]
                if stable(previous) and stable(previous) < stable(version):
                    yield alias


RETRY_DELAYS = (10, 30, 60)
TRANSIENT = re.compile(
    r"unknown blob|blob unknown|blob_unknown|unexpected EOF|connection (?:reset|aborted|refused)|"
    r"broken pipe|timed? out|timeout|temporary failure|context deadline exceeded|"
    r"\b(?:status(?: code)?|HTTP(?:/[\d.]+)?)[\s:]+5\d\d\b|"
    r"\b5\d\d (?:Internal Server Error|Bad Gateway|Service Unavailable|Gateway Timeout)",
    re.I,
)
AUTH_ERROR = re.compile(r"unauthorized|denied|forbidden|authentication required|\b(?:401|403)\b", re.I)


def push_diagnostics(ref, started):
    commands = [
        ["docker", "version", "--format", "Docker client={{.Client.Version}} server={{.Server.Version}}"],
        ["docker", "image", "inspect", "--format", "{{.Id}} {{.Os}}/{{.Architecture}} size={{.Size}}", ref],
        ["sudo", "-n", "journalctl", "-u", "docker", "--since", f"@{started}",
         "--no-pager", "-n", "30", "-o", "cat"],
    ]
    for command in commands:
        try:
            result = subprocess.run(command, capture_output=True, text=True, timeout=10, check=True)
        except (OSError, subprocess.SubprocessError) as error:
            print(f"Diagnostics unavailable ({command[0]}): {error}", flush=True)
            continue
        if command[0] == "docker":
            print(result.stdout.strip(), flush=True)
            continue
        # Only expose error categories and digests, never raw journal entries or signed URLs.
        for line in result.stdout.splitlines():
            if re.search(r"push|upload|blob|ghcr\.io|docker\.io", line, re.I):
                details = re.findall(r"sha256:[a-f0-9]{64}|\b[45]\d\d\b", line)
                reason = TRANSIENT.search(line) or AUTH_ERROR.search(line)
                if reason or details:
                    print("dockerd:", reason[0] if reason else "", *details, flush=True)


def push(ref):
    for attempt in range(len(RETRY_DELAYS) + 1):
        started = int(time.time())
        result = subprocess.run(["docker", "push", ref], stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True)
        output = re.sub(r"https?://\S+", "[URL]", result.stdout)
        print(output, end="", flush=True)
        if result.returncode == 0:
            return
        print(f"Push failed for {ref} (attempt {attempt + 1})", flush=True)
        push_diagnostics(ref, started)
        if attempt == len(RETRY_DELAYS) or AUTH_ERROR.search(output) or not TRANSIENT.search(output):
            result.check_returncode()
        delay = RETRY_DELAYS[attempt]
        print(f"Retrying push in {delay}s", flush=True)
        time.sleep(delay)


def stage(component, image, arch):
    if arch not in architectures:
        sys.exit("Unexpected platform")
    ref = f"{image}:build-{run}-{arch}"
    subprocess.run(["docker", "tag", f"learnify-ci:{component}", ref], check=True)
    push(ref)


def publish(image, names):
    # docker push can emit Docker v2 manifests, which cannot carry OCI index annotations.
    # Verify the labels on the actual native images and publish by digest.
    sources = []
    for arch in architectures:
        ref = f"{image}:build-{run}-{arch}"
        raw = subprocess.check_output(tools + ["inspect", "--raw", ref])
        source = f"{image}@sha256:{hashlib.sha256(raw).hexdigest()}"
        info = config(source)
        if (info["os"], info["architecture"]) != ("linux", arch):
            sys.exit(f"Wrong platform for {ref}")
        if info["config"]["Labels"]["org.opencontainers.image.revision"] != sha:
            sys.exit(f"Wrong revision for {ref}")
        sources.append(source)
    args = tools + ["create"]
    for name in names:
        args += ["-t", f"{image}:{name}"]
    subprocess.run(args + sources, check=True)
    index = inspect(f"{image}:{names[0]}")
    platforms = {(m["platform"]["os"], m["platform"]["architecture"]) for m in index["manifests"]}
    if platforms != {("linux", arch) for arch in architectures}:
        sys.exit(f"Unexpected platforms: {platforms}")
    with open(env["GITHUB_STEP_SUMMARY"], "a") as report:
        print(f"- `{image}` · {', '.join(names)} · linux/amd64, linux/arm64", file=report)


if __name__ == "__main__":
    action, target, *args = sys.argv[1:]
    components = ["server", "web"] if target == "all" else [target]
    if not set(components) <= {"server", "web", "agent"}:
        sys.exit("Invalid image")
    repositories = {
        "server": "docker.io/mlogclub/learnify-server",
        "web": "ghcr.io/huabeitech/learnify-web",
        "agent": "docker.io/mlogclub/learnify-agent",
    }
    images = {component: repositories[component] for component in components}
    if action == "stage":
        for component, image in images.items():
            stage(component, image, *args)
    elif action == "publish":
        plans = {image: list(tags(image)) for image in images.values()}
        for image, names in plans.items():
            publish(image, names)
    else:
        sys.exit("Unknown action")
