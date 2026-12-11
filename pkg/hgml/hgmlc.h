/* Copyright 2026 flytiger
 * SPDX-License-Identifier: Apache-2.0
 */
#ifndef PFD_HGMLC_H
#define PFD_HGMLC_H

typedef int hgmlReturn_t;
typedef struct hgmlDevice_st* hgmlDevice_t;

typedef struct {
	unsigned int version;
	unsigned long long total;
	unsigned long long reserved;
	unsigned long long free;
	unsigned long long used;
} hgmlMemoryV2;

typedef struct {
	unsigned int multiprocessorCount;
	unsigned int sharedCopyEngineCount;
	unsigned int sharedDecoderCount;
	unsigned int sharedEncoderCount;
	unsigned int sharedJpegCount;
	unsigned int sharedOfaCount;
	unsigned int gpuInstanceSliceCount;
	unsigned int computeInstanceSliceCount;
	unsigned long long memorySizeMB;
} hgmlDeviceAttributes;

typedef struct {
	unsigned int version;
	unsigned char clusterUuid[16];
	hgmlReturn_t status;
	unsigned int cliqueId;
	unsigned char state;
	unsigned int healthMask;
	unsigned char healthSummary;
} hgmlGpuFabricInfoV3;

int pfd_hgml_load(const char* path);
int pfd_hgml_dep_load(const char* name);
const char* pfd_hgml_dlerror(void);
int pfd_hgml_missing_count(void);
hgmlReturn_t pfd_hgml_init(void);
hgmlReturn_t pfd_hgml_shutdown(void);
hgmlReturn_t pfd_hgml_get_count(unsigned int* count);
hgmlReturn_t pfd_hgml_get_handle(unsigned int index, hgmlDevice_t* device);
hgmlReturn_t pfd_hgml_get_uuid(hgmlDevice_t device, char* buffer, unsigned int size);
hgmlReturn_t pfd_hgml_get_name(hgmlDevice_t device, char* buffer, unsigned int size);
hgmlReturn_t pfd_hgml_get_memory(hgmlDevice_t device, hgmlMemoryV2* memory);
hgmlReturn_t pfd_hgml_max_mig(hgmlDevice_t device, unsigned int* count);
hgmlReturn_t pfd_hgml_mig_mode(hgmlDevice_t device, unsigned int* current, unsigned int* pending);
hgmlReturn_t pfd_hgml_mig_handle(hgmlDevice_t device, unsigned int index, hgmlDevice_t* mig);
hgmlReturn_t pfd_hgml_gi_id(hgmlDevice_t device, unsigned int* id);
hgmlReturn_t pfd_hgml_ci_id(hgmlDevice_t device, unsigned int* id);
hgmlReturn_t pfd_hgml_attributes(hgmlDevice_t device, hgmlDeviceAttributes* attributes);
hgmlReturn_t pfd_hgml_get_fabric(hgmlDevice_t device, hgmlGpuFabricInfoV3* fabric);
hgmlReturn_t pfd_hgml_driver_version(char* buffer, unsigned int size);
const char* pfd_hgml_error_string(hgmlReturn_t code);

#endif
