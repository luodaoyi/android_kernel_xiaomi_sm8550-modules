// SPDX-License-Identifier: GPL-2.0-only
#include <linux/device.h>
#include <linux/module.h>
#include <linux/of.h>
#include <linux/platform_device.h>

static int __init fuxi_cnss_reprobe_init(void)
{
	struct device_node *root, *node;
	struct device *dev;
	const char *model;
	int ret = -EINVAL;

	root = of_find_node_by_path("/");
	if (of_property_read_string(root, "model", &model) ||
	    strcmp(model, "Qualcomm Technologies, Inc. 8550 fuxi")) {
		of_node_put(root);
		return -ENODEV;
	}
	of_node_put(root);

	dev = bus_find_device_by_name(&platform_bus_type, NULL,
				     "b0000000.qcom,cnss-qca-converged");
	if (!dev)
		return -ENODEV;

	device_lock(dev);
	node = dev->of_node;
	if (dev->driver) {
		ret = -EBUSY;
	} else if (node && node->parent && !strcmp(node->name, "chip_cfg") &&
		   of_device_is_compatible(node->parent,
					   "qcom,cnss-qca-converged")) {
		/* The unloaded driver left its selected child in dev->of_node. */
		dev->of_node = node->parent;
		of_node_put(node);
		pr_info("fuxi_cnss_reprobe: restored CNSS platform match node\n");
		ret = 0;
	}
	device_unlock(dev);
	put_device(dev);
	return ret;
}

static void __exit fuxi_cnss_reprobe_exit(void)
{
}

module_init(fuxi_cnss_reprobe_init);
module_exit(fuxi_cnss_reprobe_exit);
MODULE_LICENSE("GPL");
