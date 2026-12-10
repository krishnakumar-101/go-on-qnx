/*
 * openat and the rest of the *at family: which calls exist, and whether a
 * directory descriptor refers to the open directory or to its name.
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
#include <limits.h>

#define CK(name, expr) do { errno = 0; long r = (long)(expr); printf("%-44s r=%ld errno=%d (%s)\n", name, r, errno, errno ? strerror(errno) : "ok"); } while (0)

int main(void) {
    char base[] = "/data/atprobe.XXXXXX";
    if (!mkdtemp(base)) { perror("mkdtemp"); return 1; }
    chdir(base);
    mkdir("a", 0755); mkdir("a/sub", 0755); mkdir("outside", 0755);
    int f = open("a/file", O_CREAT | O_WRONLY, 0644); write(f, "hi", 2); close(f);
    f = open("outside/secret", O_CREAT | O_WRONLY, 0644); write(f, "s", 1); close(f);
    symlink("../outside/secret", "a/link");
    symlink("../outside", "a/dirlink");

    int d = open("a", O_RDONLY | O_DIRECTORY | O_CLOEXEC);
    printf("dirfd=%d\n", d);
    CK("openat(d,file)", openat(d, "file", O_RDONLY));
    CK("openat(d,link) follow", openat(d, "link", O_RDONLY));
    CK("openat(d,link,O_NOFOLLOW)", openat(d, "link", O_RDONLY | O_NOFOLLOW));
    CK("openat(d,dirlink,O_NOFOLLOW|O_DIRECTORY)", openat(d, "dirlink", O_RDONLY | O_NOFOLLOW | O_DIRECTORY));
    CK("openat(d,dirlink/secret,O_NOFOLLOW)", openat(d, "dirlink/secret", O_RDONLY | O_NOFOLLOW));
    CK("openat(d,sub,O_DIRECTORY)", openat(d, "sub", O_RDONLY | O_DIRECTORY));
    CK("openat(d,file,O_DIRECTORY)", openat(d, "file", O_RDONLY | O_DIRECTORY));
    CK("openat(d,..)", openat(d, "..", O_RDONLY | O_DIRECTORY));
    struct stat st;
    CK("fstatat(d,link,NOFOLLOW)", fstatat(d, "link", &st, AT_SYMLINK_NOFOLLOW));
    printf("  islnk=%d\n", S_ISLNK(st.st_mode));
    char buf[256];
    CK("readlinkat(d,link)", readlinkat(d, "link", buf, sizeof buf));
    CK("mkdirat(d,newdir)", mkdirat(d, "newdir", 0755));
    CK("symlinkat(target,d,newlink)", symlinkat("file", d, "newlink"));
    CK("linkat(d,file,d,hard)", linkat(d, "file", d, "hard", 0));
    CK("renameat(d,hard,d,hard2)", renameat(d, "hard", d, "hard2"));
    CK("fchmodat(d,file,0600)", fchmodat(d, "file", 0600, 0));
    CK("fchmodat(d,link,NOFOLLOW)", fchmodat(d, "link", 0600, AT_SYMLINK_NOFOLLOW));
    CK("fchownat(d,file)", fchownat(d, "file", getuid(), getgid(), AT_SYMLINK_NOFOLLOW));
    CK("utimensat(d,file)", utimensat(d, "file", NULL, AT_SYMLINK_NOFOLLOW));
    CK("unlinkat(d,hard2)", unlinkat(d, "hard2", 0));
    CK("unlinkat(d,newdir,REMOVEDIR)", unlinkat(d, "newdir", AT_REMOVEDIR));
    CK("faccessat(d,file)", faccessat(d, "file", R_OK, 0));

    /* Is the descriptor the anchor, or its recorded pathname? */
    rename("a", "moved");
    CK("after rename: openat(d,file)", openat(d, "file", O_RDONLY));
    CK("after rename: fstatat(d,file)", fstatat(d, "file", &st, 0));
    CK("after rename: mkdirat(d,x)", mkdirat(d, "x", 0755));
    CK("  stat moved/x", stat("moved/x", &st));
    CK("  stat a/x", stat("a/x", &st));
    /* replace old name with a different directory: does d follow the name? */
    mkdir("a", 0755); f = open("a/file", O_CREAT | O_WRONLY, 0644); write(f, "IMPOSTOR", 8); close(f);
    int g = openat(d, "file", O_RDONLY); int n = read(g, buf, sizeof buf - 1); buf[n > 0 ? n : 0] = 0;
    printf("after impostor: read via d -> '%s'\n", buf);
    /* removed directory */
    int e = open("outside", O_RDONLY | O_DIRECTORY);
    unlink("outside/secret"); rmdir("outside");
    CK("removed dir: openat(e,x,O_CREAT)", openat(e, "x", O_CREAT | O_WRONLY, 0644));
    /* fd from a file used as dirfd */
    int ff = open("moved/file", O_RDONLY);
    CK("openat(filefd,x)", openat(ff, "x", O_RDONLY));
    CK("openat(-5,x)", openat(-5, "x", O_RDONLY));
    printf("PATH_MAX=%d\n", PATH_MAX);
    char cwd[8192];
    /* deep getcwd */
    chdir(base);
    int depth = 0;
    for (; depth < 60; depth++) { if (mkdir("dddddddddddddddddddddddddddddd", 0755) && errno != EEXIST) break; if (chdir("dddddddddddddddddddddddddddddd")) { printf("chdir fail depth %d errno %d\n", depth, errno); break; } }
    printf("depth=%d\n", depth);
    errno = 0; char *p = getcwd(cwd, sizeof cwd); printf("getcwd -> %s len=%zu errno=%d\n", p ? "ok" : "NULL", p ? strlen(p) : 0, errno);
    return 0;
}
