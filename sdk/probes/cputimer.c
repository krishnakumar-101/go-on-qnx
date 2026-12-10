/*
 * Which thread receives SIGPROF from a timer on the process CPU-time clock,
 * and from per-thread CPU-time timers created with SIGEV_SIGNAL_THREAD.
 *
 * Run on a QNX 8.0 guest with scripts/probe-behaviour. The port's handling of
 * what this shows is described in docs/qnx-behaviour.md.
 */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <errno.h>
#include <signal.h>
#include <time.h>
#include <pthread.h>
#include <unistd.h>
#include <stdatomic.h>
#include <sys/neutrino.h>
#include <sys/siginfo.h>
static _Atomic int hits[8];
static __thread int me = -1;
static void onprof(int sig, siginfo_t *si, void *ctx) { if (me >= 0) hits[me]++; else hits[7]++; }
static int mode;
static void *worker(void *arg) {
    me = (int)(long)arg;
    if (mode == 1) {
        struct sigevent ev; timer_t t; struct itimerspec its = {{0, 10000000}, {0, 10000000}};
        clockid_t cid; int r = pthread_getcpuclockid(pthread_self(), &cid);
        memset(&ev, 0, sizeof ev);
        SIGEV_SIGNAL_THREAD_INIT(&ev, SIGPROF, 0, SI_MINAVAIL);
        if (r || timer_create(cid, &ev, &t) == -1) { printf("thread %d timer_create(cid=%d) errno=%d\n", me, (int)cid, errno); }
        else if (timer_settime(t, 0, &its, NULL) == -1) printf("settime errno=%d\n", errno);
    }
    if (me == 0 || me == 1) { volatile unsigned long x = 0; time_t end = time(NULL) + 2; while (time(NULL) < end) for (int i = 0; i < 1000000; i++) x += i; }
    else { sleep(2); }
    return NULL;
}
int main(int argc, char **argv) {
    mode = argc > 1 ? atoi(argv[1]) : 0;
    struct sigaction sa; memset(&sa, 0, sizeof sa); sa.sa_sigaction = onprof; sa.sa_flags = SA_SIGINFO; sigaction(SIGPROF, &sa, NULL);
    if (mode == 0) {
        struct sigevent ev; timer_t t; struct itimerspec its = {{0, 10000000}, {0, 10000000}};
        SIGEV_SIGNAL_INIT(&ev, SIGPROF);
        if (timer_create(CLOCK_PROCESS_CPUTIME_ID, &ev, &t) == -1) perror("timer_create process");
        timer_settime(t, 0, &its, NULL);
    }
    pthread_t th[4];
    for (long i = 0; i < 4; i++) pthread_create(&th[i], NULL, worker, (void *)i);
    for (int i = 0; i < 4; i++) pthread_join(th[i], NULL);
    printf("mode %s: busy0=%d busy1=%d idle2=%d idle3=%d other=%d (expect ~200 per busy thread)\n", mode ? "per-thread CPU timers" : "process CPU timer", hits[0], hits[1], hits[2], hits[3], hits[7]);
    return 0;
}
