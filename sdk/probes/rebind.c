/*
 * A directory descriptor after its name is given to another directory:
 * what fstat, fstatat and openat then refer to.
 *
 * Run on a QNX 8.0 guest with scripts/probe-behaviour. The port's handling of
 * what this shows is described in docs/qnx-behaviour.md.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <errno.h>
#include <fcntl.h>
#include <unistd.h>
#include <sys/stat.h>
#include <sys/iomsg.h>
#include <devctl.h>
#include <sys/dcmd_all.h>
static void show(const char *tag, int d) {
    struct stat a, b; char path[512]; struct _fdinfo info;
    printf("--- %s\n", tag);
    fstat(d, &a); printf("fstat(d) ino=%llu dev=%llu\n", (unsigned long long)a.st_ino, (unsigned long long)a.st_dev);
    const char *names[] = {".", "./", "", "./.", "f/..", NULL};
    for (int i = 0; names[i]; i++) { errno = 0; int r = fstatat(d, names[i], &b, 0); printf("fstatat(d,\"%s\") r=%d errno=%d ino=%llu\n", names[i], r, errno, r ? 0ULL : (unsigned long long)b.st_ino); }
    int o = openat(d, ".", O_RDONLY | O_DIRECTORY); if (o >= 0) { fstat(o, &b); printf("openat(d,\".\") ino=%llu\n", (unsigned long long)b.st_ino); close(o); } else printf("openat(d,.) errno=%d\n", errno);
    memset(path, 0, sizeof path); int r = iofdinfo(d, _FDINFO_FLAG_LOCALPATH, &info, path, sizeof path); printf("iofdinfo r=%d errno=%d path='%s'\n", r, r < 0 ? errno : 0, path);
    if (path[0]) { r = lstat(path, &b); printf("lstat(path) r=%d ino=%llu islnk=%d\n", r, r ? 0ULL : (unsigned long long)b.st_ino, r ? 0 : S_ISLNK(b.st_mode)); r = stat(path, &b); printf("stat(path) r=%d ino=%llu\n", r, r ? 0ULL : (unsigned long long)b.st_ino); }
    int f = openat(d, "f", O_RDONLY); char buf[32] = {0}; if (f >= 0) { read(f, buf, 31); close(f); } printf("openat(d,f) -> '%s'\n", buf);
}
int main(void) {
    char base[] = "/data/rbprobe.XXXXXX"; mkdtemp(base); chdir(base);
    mkdir("root", 0755); mkdir("outside", 0755);
    int f = open("root/f", O_CREAT | O_WRONLY, 0644); write(f, "inside", 6); close(f);
    f = open("outside/f", O_CREAT | O_WRONLY, 0644); write(f, "secret", 6); close(f);
    int d = open("root", O_RDONLY | O_DIRECTORY);
    show("original", d);
    rename("root", "moved"); show("renamed away", d);
    symlink("outside", "root"); show("name is symlink to outside", d);
    unlink("root"); rename("outside", "root"); show("name is other directory", d);
    return 0;
}
