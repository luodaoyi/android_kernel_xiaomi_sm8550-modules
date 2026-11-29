# SPDX-License-Identifier: GPL-2.0-only

ccflags-y += -Wmissing-prototypes

ifeq ($(CONFIG_CNSS_OUT_OF_TREE),y)
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/cnss_utils
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/inc
else
ccflags-y += -I$(srctree)/drivers/net/wireless/cnss_utils
endif

ifeq ($(CONFIG_CNSS_HW_SECURE_DISABLE), y)
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/../../securemsm-kernel/smcinvoke/
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/../../securemsm-kernel/linux/
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/../../securemsm-kernel/include/linux/
ccflags-y += -I$(WLAN_PLATFORM_ROOT)/../../securemsm-kernel/include/uapi/linux/
endif

obj-$(CONFIG_CNSS2) += cnss2_he160.o

cnss2_he160-y := main.o
cnss2_he160-y += bus.o
cnss2_he160-y += debug.o
cnss2_he160-y += pci.o
cnss2_he160-y += power.o
cnss2_he160-y += genl.o
cnss2_he160-$(CONFIG_PCI_MSM) += pci_qcom.o
cnss2_he160-$(CONFIG_PCIE_QCOM_ECAM) += pci_qcom_ecam.o
cnss2_he160-$(CONFIG_CNSS2_QMI) += qmi.o coexistence_service_v01.o
