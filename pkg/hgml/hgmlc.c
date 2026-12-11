//go:build linux && cgo

/* Copyright 2026 flytiger
 * SPDX-License-Identifier: Apache-2.0
 */
#include "hgmlc.h"
#include <dlfcn.h>
#include <stddef.h>

typedef hgmlReturn_t (*fn_init)(void);
typedef hgmlReturn_t (*fn_shutdown)(void);
typedef hgmlReturn_t (*fn_count)(unsigned int*);
typedef hgmlReturn_t (*fn_handle)(unsigned int, hgmlDevice_t*);
typedef hgmlReturn_t (*fn_string)(hgmlDevice_t, char*, unsigned int);
typedef hgmlReturn_t (*fn_memory)(hgmlDevice_t, hgmlMemoryV2*);
typedef hgmlReturn_t (*fn_max_mig)(hgmlDevice_t, unsigned int*);
typedef hgmlReturn_t (*fn_mig_mode)(hgmlDevice_t, unsigned int*, unsigned int*);
typedef hgmlReturn_t (*fn_mig_handle)(hgmlDevice_t, unsigned int, hgmlDevice_t*);
typedef hgmlReturn_t (*fn_id)(hgmlDevice_t, unsigned int*);
typedef hgmlReturn_t (*fn_attributes)(hgmlDevice_t, hgmlDeviceAttributes*);
typedef hgmlReturn_t (*fn_fabric)(hgmlDevice_t, hgmlGpuFabricInfoV3*);
typedef hgmlReturn_t (*fn_driver)(char*, unsigned int);
typedef const char* (*fn_error)(hgmlReturn_t);

static void* library = NULL;
static void* dependencies[8];
static int dependency_count = 0;
static int missing_count = 0;
static fn_init p_init;
static fn_shutdown p_shutdown;
static fn_count p_count;
static fn_handle p_handle;
static fn_string p_uuid;
static fn_string p_name;
static fn_memory p_memory;
static fn_max_mig p_max_mig;
static fn_mig_mode p_mig_mode;
static fn_mig_handle p_mig_handle;
static fn_id p_gi_id;
static fn_id p_ci_id;
static fn_attributes p_attributes;
static fn_fabric p_fabric;
static fn_driver p_driver;
static fn_error p_error;

int pfd_hgml_load(const char* path) {
	if (library != NULL) return 1;
	library = dlopen(path, RTLD_NOW | RTLD_GLOBAL);
	if (library == NULL) return 0;

	void** slots[] = {
		(void**)&p_init, (void**)&p_shutdown, (void**)&p_count,
		(void**)&p_handle, (void**)&p_uuid, (void**)&p_name,
		(void**)&p_memory, (void**)&p_max_mig, (void**)&p_mig_mode,
		(void**)&p_mig_handle, (void**)&p_gi_id, (void**)&p_ci_id,
		(void**)&p_attributes, (void**)&p_driver, (void**)&p_error,
		(void**)&p_fabric,
	};
	const char* names[] = {
		"hgmlInit_v2", "hgmlShutdown", "hgmlDeviceGetCount_v2",
		"hgmlDeviceGetHandleByIndex_v2", "hgmlDeviceGetUUID", "hgmlDeviceGetName",
		"hgmlDeviceGetMemoryInfo_v2", "hgmlDeviceGetMaxMigDeviceCount", "hgmlDeviceGetMigMode",
		"hgmlDeviceGetMigDeviceHandleByIndex", "hgmlDeviceGetGpuInstanceId", "hgmlDeviceGetComputeInstanceId",
		"hgmlDeviceGetAttributes_v2", "hgmlSystemGetDriverVersion", "hgmlErrorString",
		"hgmlDeviceGetGpuFabricInfoV",
	};
	missing_count = 0;
	for (size_t i = 0; i < sizeof(slots)/sizeof(slots[0]); i++) {
		*slots[i] = dlsym(library, names[i]);
		if (*slots[i] == NULL) missing_count++;
	}
	if (missing_count != 0) {
		dlclose(library);
		library = NULL;
		for (size_t i = 0; i < sizeof(slots)/sizeof(slots[0]); i++) *slots[i] = NULL;
		return 0;
	}
	return 1;
}

int pfd_hgml_dep_load(const char* name) {
	if (dependency_count >= 8) return 0;
	void* handle = dlopen(name, RTLD_NOW | RTLD_GLOBAL);
	if (handle == NULL) return 0;
	dependencies[dependency_count++] = handle;
	return 1;
}

const char* pfd_hgml_dlerror(void) { return dlerror(); }
int pfd_hgml_missing_count(void) { return missing_count; }
hgmlReturn_t pfd_hgml_init(void) { return p_init ? p_init() : 1; }
hgmlReturn_t pfd_hgml_shutdown(void) { return p_shutdown ? p_shutdown() : 1; }
hgmlReturn_t pfd_hgml_get_count(unsigned int* c) { return p_count ? p_count(c) : 1; }
hgmlReturn_t pfd_hgml_get_handle(unsigned int i, hgmlDevice_t* d) { return p_handle ? p_handle(i, d) : 1; }
hgmlReturn_t pfd_hgml_get_uuid(hgmlDevice_t d, char* b, unsigned int n) { return p_uuid ? p_uuid(d, b, n) : 1; }
hgmlReturn_t pfd_hgml_get_name(hgmlDevice_t d, char* b, unsigned int n) { return p_name ? p_name(d, b, n) : 1; }
hgmlReturn_t pfd_hgml_get_memory(hgmlDevice_t d, hgmlMemoryV2* m) { return p_memory ? p_memory(d, m) : 1; }
hgmlReturn_t pfd_hgml_max_mig(hgmlDevice_t d, unsigned int* c) { return p_max_mig ? p_max_mig(d, c) : 1; }
hgmlReturn_t pfd_hgml_mig_mode(hgmlDevice_t d, unsigned int* c, unsigned int* p) { return p_mig_mode ? p_mig_mode(d, c, p) : 1; }
hgmlReturn_t pfd_hgml_mig_handle(hgmlDevice_t d, unsigned int i, hgmlDevice_t* m) { return p_mig_handle ? p_mig_handle(d, i, m) : 1; }
hgmlReturn_t pfd_hgml_gi_id(hgmlDevice_t d, unsigned int* i) { return p_gi_id ? p_gi_id(d, i) : 1; }
hgmlReturn_t pfd_hgml_ci_id(hgmlDevice_t d, unsigned int* i) { return p_ci_id ? p_ci_id(d, i) : 1; }
hgmlReturn_t pfd_hgml_attributes(hgmlDevice_t d, hgmlDeviceAttributes* a) { return p_attributes ? p_attributes(d, a) : 1; }
hgmlReturn_t pfd_hgml_get_fabric(hgmlDevice_t d, hgmlGpuFabricInfoV3* f) { return p_fabric ? p_fabric(d, f) : 1; }
hgmlReturn_t pfd_hgml_driver_version(char* b, unsigned int n) { return p_driver ? p_driver(b, n) : 1; }
const char* pfd_hgml_error_string(hgmlReturn_t r) { return p_error ? p_error(r) : "HGML is not loaded"; }
