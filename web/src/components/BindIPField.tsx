import { useEffect, useState } from "react";
import type { NetworkInterface } from "../lib/api";
import { Input, Select } from "./ui";

const DEFAULT_ROUTE_VALUE = "__default__";
const CUSTOM_VALUE = "__custom__";

/**
 * Dynamic outbound IPv4 binding selector (BL-008):
 * - Defaults to a full-width Select displaying "默认路由（不绑定）".
 * - Only shrinks to the left and reveals a manual IPv4 input when "自定义 IPv4…" is chosen.
 */
export function BindIPField({
  value,
  onChange,
  interfaces,
  disabled,
}: {
  value: string;
  onChange: (next: string) => void;
  interfaces: NetworkInterface[];
  disabled?: boolean;
}) {
  const isKnownInterface = value !== "" && interfaces.some((i) => i.ip === value);
  const [customMode, setCustomMode] = useState<boolean>(() => value !== "" && !isKnownInterface);

  useEffect(() => {
    if (value !== "" && !interfaces.some((i) => i.ip === value)) {
      setCustomMode(true);
    } else if (value === "") {
      // Only exit customMode automatically if cleared externally while not actively typing;
      // keeping customMode controlled via select change handles user clearing input cleanly.
    }
  }, [value, interfaces]);

  const selectValue = customMode
    ? CUSTOM_VALUE
    : value === ""
    ? DEFAULT_ROUTE_VALUE
    : isKnownInterface
    ? value
    : CUSTOM_VALUE;

  const options = [
    { value: DEFAULT_ROUTE_VALUE, label: "默认路由（不绑定）", description: "跟随系统默认出站路由" },
    ...interfaces.map((iface) => ({
      value: iface.ip,
      label: `${iface.name} (${iface.ip})`,
      description: `绑定网卡 ${iface.ip}`,
    })),
    { value: CUSTOM_VALUE, label: "自定义 IPv4…", description: "手动输入本机出站 IPv4 地址" },
  ];

  const handleSelectChange = (val: string) => {
    if (val === DEFAULT_ROUTE_VALUE) {
      setCustomMode(false);
      onChange("");
    } else if (val === CUSTOM_VALUE) {
      setCustomMode(true);
      if (isKnownInterface) {
        onChange("");
      }
    } else {
      setCustomMode(false);
      onChange(val);
    }
  };

  return (
    <div className="flex items-center gap-2">
      <Select
        value={selectValue}
        onValueChange={handleSelectChange}
        options={options}
        disabled={disabled}
        className={customMode ? "w-36 shrink-0" : "w-full"}
      />
      {customMode && (
        <Input
          placeholder="如 10.10.24.108"
          value={value}
          onChange={(e) => onChange(e.target.value)}
          disabled={disabled}
          className="flex-1 min-w-0 font-mono text-xs"
        />
      )}
    </div>
  );
}
