// SPDX-License-Identifier: Apache-2.0

#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define GENERIC_BDF "kiwi/bdwlan.elf"
#define M3_BDF "kiwi/bd_m3.elf"
#define HWID_PARAMS "/sys/module/hwid/parameters/"

static bool read_hwid(const char *path, char *value, size_t size) {
    FILE *parameter = fopen(path, "re");
    if (parameter == NULL) {
        perror(path);
        return false;
    }
    const bool read_ok = fgets(value, size, parameter) != NULL;
    if (!read_ok) {
        fprintf(stderr, "Could not read %s\n", path);
    }
    fclose(parameter);
    return read_ok;
}

static int print_firmware(const char *firmware) {
    const size_t length = strlen(firmware);
    if (write(STDOUT_FILENO, firmware, length) != (ssize_t)length) {
        perror("FIRMWARE output");
        return EXIT_FAILURE;
    }
    return EXIT_SUCCESS;
}

int main(void) {
    const char *firmware = getenv("FIRMWARE");
    if (firmware == NULL) {
        fputs("FIRMWARE is not set\n", stderr);
        return EXIT_FAILURE;
    }
    if (strcmp(firmware, GENERIC_BDF) != 0) {
        return print_firmware(firmware);
    }

    char project[16];
    char hwid[16];
    if (!read_hwid(HWID_PARAMS "project", project, sizeof(project)) ||
        !read_hwid(HWID_PARAMS "hwid_value", hwid, sizeof(hwid))) {
        return EXIT_FAILURE;
    }

    // Match the same hardware ID used by the stock M3 board.
    const bool m3 = strcmp(project, "2\n") == 0 && strcmp(hwid, "589824\n") == 0;
    return print_firmware(m3 ? M3_BDF : firmware);
}
