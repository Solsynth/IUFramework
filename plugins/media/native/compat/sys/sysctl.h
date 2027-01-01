/* Zig's glibc headers omit <sys/sysctl.h>, while glibc releases before
 * 2.32 still carry the sysctl function FFmpeg's configure probes for; the
 * Linux cross build therefore needs the header for libavutil/cpu.c's
 * include. cpu.c uses nothing from it unless HAVE_SYSCTLBYNAME, which is
 * off on Linux. */
