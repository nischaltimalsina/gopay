"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar";

const navItems = [
  {
    group: "Overview",
    items: [{ title: "Dashboard", href: "/", icon: "📊" }],
  },
  {
    group: "Management",
    items: [
      { title: "Cards", href: "/cards", icon: "💳" },
      { title: "Merchants", href: "/merchants", icon: "🏪" },
      { title: "Agents", href: "/agents", icon: "👤" },
      { title: "Terminals", href: "/terminals", icon: "📱" },
    ],
  },
  {
    group: "Finance",
    items: [
      { title: "Settlements", href: "/settlements", icon: "💰" },
      { title: "Concessions", href: "/concessions", icon: "🎫" },
    ],
  },
  {
    group: "Compliance",
    items: [
      { title: "Float Status", href: "/compliance", icon: "✅" },
      { title: "Fraud Alerts", href: "/fraud", icon: "🚨" },
    ],
  },
];

export function AppSidebar() {
  const pathname = usePathname();

  return (
    <Sidebar>
      <SidebarHeader className="border-b px-6 py-4">
        <Link href="/" className="flex items-center gap-2">
          <span className="text-lg font-bold">Go Payment</span>
        </Link>
        <span className="text-xs text-muted-foreground">Admin Dashboard</span>
      </SidebarHeader>
      <SidebarContent>
        {navItems.map((group) => (
          <SidebarGroup key={group.group}>
            <SidebarGroupLabel>{group.group}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {group.items.map((item) => (
                  <SidebarMenuItem key={item.href}>
                    <SidebarMenuButton
                      render={<Link href={item.href} />}
                      isActive={pathname === item.href}
                    >
                      <span>{item.icon}</span>
                      <span>{item.title}</span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
      </SidebarContent>
    </Sidebar>
  );
}
