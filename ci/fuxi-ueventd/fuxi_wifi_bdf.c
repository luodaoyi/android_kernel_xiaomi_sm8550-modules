// SPDX-License-Identifier: Apache-2.0

#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define GENERIC_BDF "kiwi/bdwlan.elf"
#define M3_BDF "kiwi/bd_m3.elf"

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

    FILE *cmdline = fopen("/proc/cmdline", "re");
    if (cmdline == NULL) {
        perror("/proc/cmdline");
        return EXIT_FAILURE;
    }
    char *line = NULL;
    size_t size = 0;
    const bool read_ok = getline(&line, &size, cmdline) >= 0;
    if (!read_ok) {
        perror("/proc/cmdline");
    }
    fclose(cmdline);
    if (!read_ok) {
        free(line);
        return EXIT_FAILURE;
    }

    bool project_match = false;
    bool hwid_match = false;
    char *next;
    // This bootloader hardware ID uses the M3 board data in the stock driver.
    for (char *arg = strtok_r(line, " \t\n", &next); arg != NULL;
         arg = strtok_r(NULL, " \t\n", &next)) {
        project_match |= strcmp(arg, "hwid.project=2") == 0;
        hwid_match |= strcmp(arg, "hwid.hwid_value=589824") == 0;
    }
    free(line);

    return print_firmware(project_match && hwid_match ? M3_BDF : firmware);
}
