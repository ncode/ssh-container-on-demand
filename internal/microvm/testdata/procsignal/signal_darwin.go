//go:build darwin && cgo

// Package procsignal provides identity-bound termination to the native test harness.
package procsignal

/*
#include <errno.h>
#include <libproc.h>
#include <mach/mach.h>
#include <signal.h>

static int terminate_owner(int pid, uint64_t start) {
	mach_port_t name;
	if (task_name_for_pid(mach_task_self(), pid, &name) != KERN_SUCCESS) return EPERM;
	audit_token_t token;
	mach_msg_type_number_t count = TASK_AUDIT_TOKEN_COUNT;
	kern_return_t kr = task_info(name, TASK_AUDIT_TOKEN, (task_info_t)&token, &count);
	mach_port_deallocate(mach_task_self(), name);
	if (kr != KERN_SUCCESS) return EPERM;

	// Bind the original observation to the captured token before signaling.
	struct proc_bsdinfo info;
	if (proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &info, sizeof(info)) != sizeof(info))
		return errno ? errno : ESRCH;
	if (info.pbi_start_tvsec * 1000000000ULL + info.pbi_start_tvusec * 1000 != start)
		return ESRCH;
	return proc_signal_with_audittoken(&token, SIGKILL);
}
*/
import "C"

import "syscall"

func Terminate(pid int, start uint64) error {
	if code := C.terminate_owner(C.int(pid), C.uint64_t(start)); code != 0 {
		return syscall.Errno(code)
	}
	return nil
}
