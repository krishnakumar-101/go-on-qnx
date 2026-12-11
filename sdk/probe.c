#ifndef _QNX_SOURCE
#define _QNX_SOURCE
#endif

#include <errno.h>
#include <poll.h>
#include <pthread.h>
#include <semaphore.h>
#include <signal.h>
#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <sys/mman.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/utsname.h>
#include <time.h>
#include <ucontext.h>
#include <unistd.h>

#if !defined(__QNXNTO__) || (!defined(__x86_64__) && !defined(__aarch64__))
#error "Compile this probe with the QNX SDP x86_64 or aarch64le target."
#endif

#define TYPE(T) printf(#T " size=%zu align=%zu\n", sizeof(T), _Alignof(T))
#define FIELD(T, F) printf(#T "." #F " offset=%zu\n", offsetof(T, F))
#define VALUE(C) printf(#C "=%lld\n", (long long)(C))

static void fail(const char *operation, int error) {
    fprintf(stderr, "%s: %s\n", operation, strerror(error));
    exit(EXIT_FAILURE);
}

static void *post_semaphore(void *argument) {
    if (sem_post(argument) == -1)
        fail("sem_post", errno);
    return NULL;
}

static void check_thread_and_timer(void) {
    sem_t sem;
    pthread_t thread;
    struct timespec deadline;
    if (sem_init(&sem, 0, 0) == -1)
        fail("sem_init", errno);
    if (clock_gettime(CLOCK_MONOTONIC, &deadline) == -1)
        fail("clock_gettime", errno);
    deadline.tv_sec += 5;

    int status = pthread_create(&thread, NULL, post_semaphore, &sem);
    if (status != 0)
        fail("pthread_create", status);
    while (sem_timedwait_monotonic(&sem, &deadline) == -1) {
        if (errno != EINTR)
            fail("sem_timedwait_monotonic", errno);
    }
    status = pthread_join(thread, NULL);
    if (status != 0)
        fail("pthread_join", status);
    if (sem_destroy(&sem) == -1)
        fail("sem_destroy", errno);
    puts("PASS pthread, semaphore and monotonic clock");
}

static void check_poll(void) {
    int descriptors[2];
    if (pipe(descriptors) == -1)
        fail("pipe", errno);
    char marker = 'q';
    if (write(descriptors[1], &marker, 1) != 1)
        fail("write", errno);

    struct pollfd wait = {.fd = descriptors[0], .events = POLLIN};
    int ready = poll(&wait, 1, 5000);
    if (ready == -1)
        fail("poll", errno);
    if (ready != 1 || (wait.revents & POLLIN) == 0)
        fail("poll did not report readable pipe", EIO);
    char received;
    if (read(descriptors[0], &received, 1) != 1 || received != marker)
        fail("read did not return the pipe marker", EIO);
    if (close(descriptors[0]) == -1 || close(descriptors[1]) == -1)
        fail("close", errno);
    puts("PASS poll and wakeup pipe");
}

static volatile sig_atomic_t signal_seen;
static volatile sig_atomic_t ran_on_signal_stack;
static uintptr_t signal_stack_start;
static uintptr_t signal_stack_end;

static void signal_handler(int value) {
    char marker;
    const uintptr_t address = (uintptr_t)&marker;
    signal_seen = value;
    ran_on_signal_stack = address >= signal_stack_start && address < signal_stack_end;
}

static void check_signal_stack(void) {
    const size_t capacity = 64 * 1024;
    void *storage = malloc(capacity);
    if (storage == NULL)
        fail("malloc", ENOMEM);
    signal_stack_start = (uintptr_t)storage;
    signal_stack_end = signal_stack_start + capacity;

    stack_t old_stack, stack = {.ss_sp = storage, .ss_size = capacity};
    if (sigaltstack(&stack, &old_stack) == -1)
        fail("sigaltstack", errno);
    struct sigaction old_action, action;
    memset(&action, 0, sizeof(action));
    action.sa_flags = SA_ONSTACK;
    action.sa_handler = signal_handler;
    if (sigemptyset(&action.sa_mask) == -1 || sigaction(SIGUSR1, &action, &old_action) == -1)
        fail("sigaction", errno);
    if (raise(SIGUSR1) != 0)
        fail("raise", errno);
    if (signal_seen != SIGUSR1 || !ran_on_signal_stack)
        fail("SIGUSR1 handler did not use its alternate stack", EIO);
    if (sigaction(SIGUSR1, &old_action, NULL) == -1 || sigaltstack(&old_stack, NULL) == -1)
        fail("restoring signal configuration", errno);
    free(storage);
    puts("PASS sigaction and alternate signal stack");
}

static void check_mapping(size_t page_size) {
    void *address = mmap(NULL, page_size, PROT_NONE, MAP_PRIVATE | MAP_ANON, -1, 0);
    if (address == MAP_FAILED)
        fail("mmap", errno);
    if (mprotect(address, page_size, PROT_READ | PROT_WRITE) == -1)
        fail("mprotect", errno);
    memset(address, 0xa5, page_size);
    if (munmap(address, page_size) == -1)
        fail("munmap", errno);
    puts("PASS anonymous memory mapping");
}

int main(void) {
    struct utsname system;
    if (uname(&system) == -1) {
        perror("uname");
        return 1;
    }
    printf("sysname=%s release=%s machine=%s\n", system.sysname, system.release, system.machine);
    if (system.release[0] != '8' || system.release[1] != '.') {
        fputs("The probe requires a QNX OS 8.x guest.\n", stderr);
        return 1;
    }

    TYPE(void *);
    TYPE(off_t);
    TYPE(pthread_t);
    TYPE(pthread_attr_t);
    TYPE(sem_t);
    TYPE(sigset_t);
    TYPE(siginfo_t);
    TYPE(struct sigaction);
    TYPE(ucontext_t);
    TYPE(mcontext_t);
    TYPE(struct timespec);
    TYPE(struct stat);
    TYPE(struct sockaddr_storage);
    TYPE(struct pollfd);
    FIELD(ucontext_t, uc_mcontext);
    FIELD(struct timespec, tv_sec);
    FIELD(struct timespec, tv_nsec);
    FIELD(struct pollfd, fd);
    FIELD(struct pollfd, events);
    FIELD(struct pollfd, revents);
    VALUE(CLOCK_MONOTONIC);
    VALUE(CLOCK_REALTIME);
    VALUE(PROT_NONE);
    VALUE(PROT_READ);
    VALUE(PROT_WRITE);
    VALUE(MAP_ANON);
    VALUE(MAP_PRIVATE);
    VALUE(MAP_FIXED);
    VALUE(EAGAIN);
    VALUE(EINTR);
    VALUE(ENOMEM);
    VALUE(ETIMEDOUT);
    VALUE(SIGURG);
    VALUE(SIGSEGV);
    VALUE(POLLIN);
    VALUE(POLLOUT);
    const long page_size = sysconf(_SC_PAGESIZE);
    const long cpu_count = sysconf(_SC_NPROCESSORS_ONLN);
    if (page_size <= 0 || cpu_count <= 0)
        fail("sysconf", EINVAL);
    printf("page_size=%ld online_cpus=%ld\n", page_size, cpu_count);
    check_thread_and_timer();
    check_poll();
    check_signal_stack();
    check_mapping((size_t)page_size);
    return 0;
}
