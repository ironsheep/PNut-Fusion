/* Linked only into the coverage build of OpenSpin: on a fatal signal, write the gcov
   counters before the process dies, so a run that crashes still records the lines it ran. */
#include <signal.h>
#include <string.h>

extern void __gcov_dump(void);

static void dump_and_die(int sig)
{
    __gcov_dump();
    signal(sig, SIG_DFL);
    raise(sig);
}

__attribute__((constructor)) static void install(void)
{
    struct sigaction sa;
    memset(&sa, 0, sizeof sa);
    sa.sa_handler = dump_and_die;
    sigaction(SIGSEGV, &sa, 0);
    sigaction(SIGBUS, &sa, 0);
    sigaction(SIGABRT, &sa, 0);
    sigaction(SIGFPE, &sa, 0);
}
