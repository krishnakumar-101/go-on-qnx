/*
 * rename with a trailing slash, a final "." and a symbolic link at the
 * destination.
 *
 * Run on a QNX 8.0 guest with scripts/probe-behaviour. The port's handling of
 * what this shows is described in docs/qnx-behaviour.md.
 */
#include <stdio.h>
#include <stdlib.h>
#include <errno.h>
#include <fcntl.h>
#include <unistd.h>
#include <sys/stat.h>
#define T(a,b) do { errno=0; int r = rename(a,b); struct stat st; int l = lstat(b,&st); printf("rename(%s, %s) r=%d errno=%d ; after: target %s\n", a, b, r, errno, l? "absent" : S_ISDIR(st.st_mode)?"dir":S_ISLNK(st.st_mode)?"symlink":"file"); } while(0)
int main(void) {
    char base[] = "/data/rnprobe.XXXXXX"; mkdtemp(base); chdir(base);
    mkdir("d1",0755); symlink("absent","l1"); T("d1/","l1");
    mkdir("d2",0755); mkdir("real",0755); symlink("real","l2"); T("d2/","l2");
    mkdir("d3",0755); symlink("absent","l3"); T("d3","l3");
    mkdir("d4",0755); close(open("f4",O_CREAT|O_WRONLY,0644)); T("d4/","f4");
    mkdir("d5",0755); close(open("f5",O_CREAT|O_WRONLY,0644)); T("d5","f5");
    close(open("f6",O_CREAT|O_WRONLY,0644)); T("f6/","g6");
    mkdir("d7",0755); T("d7/.","o7"); mkdir("d8",0755); T("d8/","o8/");
    mkdir("d9",0755); mkdir("e9",0755); T("d9","e9");
    return 0;
}
