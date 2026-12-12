import { theme, type ThemeConfig } from 'antd';

export function createWebAntdTheme(readToken: (name: string) => string): ThemeConfig {
  return {
    algorithm: readToken('--theme-dark').trim() === '1' ? theme.darkAlgorithm : theme.defaultAlgorithm,
    token: {
      colorPrimary: readToken('--color-primary'),
      colorSuccess: readToken('--color-success'),
      colorWarning: readToken('--color-warning'),
      colorError: readToken('--color-danger'),
      colorInfo: readToken('--color-primary'),
      borderRadius: 8,
      colorText: readToken('--text-primary'),
      colorTextSecondary: readToken('--text-secondary'),
      colorTextTertiary: readToken('--text-muted'),
      colorBgLayout: 'transparent',
      colorBgContainer: readToken('--antd-bg-container'),
      colorBgElevated: readToken('--antd-bg-elevated'),
      colorBorder: readToken('--antd-border'),
      fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Arial, sans-serif",
      fontSize: 14,
      controlHeight: 36,
      boxShadow: readToken('--antd-shadow')
    },
    components: {
      Button: {
        controlHeight: 36,
        paddingInline: 16,
        borderRadius: 8,
        fontWeight: 500
      },
      Input: {
        controlHeight: 36,
        colorTextPlaceholder: readToken('--text-placeholder'),
        borderRadius: 8
      },
      Select: {
        controlHeight: 36,
        borderRadius: 8
      },
      DatePicker: {
        controlHeight: 36,
        borderRadius: 8
      },
      Table: {
        headerBg: readToken('--antd-bg-container'),
        headerColor: readToken('--text-secondary'),
        headerSplitColor: readToken('--glass-border'),
        rowHoverBg: readToken('--antd-row-hover'),
        borderColor: readToken('--glass-border'),
        cellFontSize: 14,
        cellPaddingInline: 14,
        cellPaddingBlock: 10,
        headerBorderRadius: 12
      },
      Card: {
        borderRadiusLG: 12,
        colorBorderSecondary: readToken('--antd-card-border'),
        paddingLG: 20
      },
      Menu: {
        darkItemBg: 'transparent',
        darkSubMenuItemBg: 'transparent',
        darkItemColor: readToken('--antd-menu-text'),
        darkItemHoverColor: readToken('--antd-menu-highlight'),
        darkItemHoverBg: readToken('--antd-menu-hover'),
        darkItemSelectedBg: readToken('--antd-menu-selected'),
        darkItemSelectedColor: readToken('--antd-menu-highlight'),
        itemBorderRadius: 8,
        itemMarginInline: 8,
        iconSize: 14
      },
      Breadcrumb: {
        separatorColor: readToken('--antd-breadcrumb-separator'),
        itemColor: readToken('--text-primary'),
        lastItemColor: readToken('--text-muted'),
        linkColor: readToken('--text-primary'),
        linkHoverColor: readToken('--color-primary'),
        fontSize: 14
      },
      Tag: {
        borderRadiusSM: 4
      },
      Pagination: {
        borderRadius: 8
      },
      Drawer: {
        paddingLG: 24,
        colorBgElevated: readToken('--antd-drawer-bg')
      },
      Message: {
        borderRadiusLG: 12
      },
      Notification: {
        borderRadiusLG: 12
      },
      Modal: {
        borderRadiusLG: 16
      },
      Dropdown: {
        borderRadiusLG: 8,
        colorBgElevated: readToken('--antd-dropdown-bg')
      }
    }
  };
}
