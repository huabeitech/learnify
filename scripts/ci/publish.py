"""Upload tested native images and promote a complete pair of architectures."""
import json
import os
import re
import subprocess
import sys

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
                previous = current.get("annotations", {}).get("org.opencontainers.image.version", "")
                if stable(previous) and stable(previous) < stable(version):
                    yield alias


def stage(component, image, arch):
    if arch not in architectures:
        sys.exit("Unexpected platform")
    ref = f"{image}:build-{run}-{arch}"
    subprocess.run(["docker", "tag", f"learnify-ci:{component}", ref], check=True)
    subprocess.run(["docker", "push", ref], check=True)


def publish(image, names):
    version = env["GITHUB_REF_NAME"][1:] if env["GITHUB_REF_TYPE"] == "tag" else names[0]
    args = tools + ["create", "--annotation", f"index:org.opencontainers.image.version={version}",
                    "--annotation", f"index:org.opencontainers.image.revision={sha}"]
    for name in names:
        args += ["-t", f"{image}:{name}"]
    subprocess.run(args + [f"{image}:build-{run}-{arch}" for arch in architectures], check=True)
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
    images = {c: f"ghcr.io/huabeitech/learnify-{c}" for c in components}
    if action == "stage":
        for component, image in images.items():
            stage(component, image, *args)
    elif action == "publish":
        plans = {image: list(tags(image)) for image in images.values()}
        for image, names in plans.items():
            publish(image, names)
    else:
        sys.exit("Unknown action")
