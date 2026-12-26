"""Fixed entry point for the Agent's isolated Python jobs."""
import ctypes
import errno
import os
import runpy
import sys

if not sys.flags.isolated or sys.argv[1:] != ["/tmp/job.py"] or (os.getuid(), os.getgid()) != (65534, 65534):
    sys.exit("unexpected sandbox invocation")

os.closerange(3, 1 << 20)
lib = ctypes.CDLL("libseccomp.so.2")
lib.seccomp_init.restype = ctypes.c_void_p
policy = ctypes.c_void_p(lib.seccomp_init(0x7FFF0000))  # SCMP_ACT_ALLOW
if not policy:
    sys.exit("cannot initialize seccomp")
for name in (
    "socket", "socketpair", "connect", "bind", "sendto", "sendmsg", "sendmmsg",
    "io_uring_setup", "ptrace", "pidfd_getfd",
):
    number = lib.seccomp_syscall_resolve_name(name.encode())
    if number < 0 or lib.seccomp_rule_add(policy, 0x50000 | errno.EPERM, number, 0):
        sys.exit(f"cannot restrict {name}")
if lib.seccomp_load(policy):
    sys.exit("cannot apply seccomp")
lib.seccomp_release(policy)

sys.argv.pop(0)
runpy.run_path("/tmp/job.py", run_name="__main__")
