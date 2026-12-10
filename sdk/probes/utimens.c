/*
 * Timestamp resolution of utimensat and futimens on the filesystem holding
 * the directory given as the first argument.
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
static void show(const char *what, int r) { struct stat st; stat("f", &st); printf("%-40s r=%d errno=%d mtime=%ld.%09ld atime=%ld.%09ld\n", what, r, r?errno:0, (long)st.st_mtim.tv_sec, (long)st.st_mtim.tv_nsec,(long)st.st_atim.tv_sec,(long)st.st_atim.tv_nsec); }
int main(int argc, char **argv) {
    char base[64]; snprintf(base, sizeof base, "%s/utprobe.XXXXXX", argc > 1 ? argv[1] : "/data");
    if (!mkdtemp(base)) { perror("mkdtemp"); return 1; }
    chdir(base); close(open("f", O_CREAT|O_WRONLY, 0644));
    int d = open(".", O_RDONLY|O_DIRECTORY);
    struct timespec ts[2] = {{1000000000, 123456789}, {1000000001, 987654321}};
    show("utimensat(AT_FDCWD,f,0)", utimensat(AT_FDCWD, "f", ts, 0));
    ts[0].tv_sec++; ts[1].tv_sec++;
    show("utimensat(AT_FDCWD,f,NOFOLLOW)", utimensat(AT_FDCWD, "f", ts, AT_SYMLINK_NOFOLLOW));
    ts[0].tv_sec++; ts[1].tv_sec++;
    show("utimensat(d,f,0)", utimensat(d, "f", ts, 0));
    ts[0].tv_sec++; ts[1].tv_sec++;
    show("utimensat(d,f,NOFOLLOW)", utimensat(d, "f", ts, AT_SYMLINK_NOFOLLOW));
    ts[0].tv_sec++; ts[1].tv_sec++;
    int f = open("f", O_WRONLY);
    show("futimens(f)", futimens(f, ts));
    ts[0].tv_sec++; ts[1].tv_sec++;
    ts[0].tv_nsec = UTIME_OMIT;
    show("utimensat(d,f,0) omit atime", utimensat(d, "f", ts, 0));
    return 0;
}
