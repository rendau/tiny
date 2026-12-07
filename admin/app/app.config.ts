export default defineAppConfig({
  ui: {
    colors: {
      primary: 'terracotta',
      neutral: 'stone',
      success: 'olive',
      warning: 'amber',
      error: 'red',
    },
    card: {
      slots: {
        root: 'rounded-xl shadow-(--app-shadow)',
      },
    },
    tabs: {
      variants: {
        variant: {
          pill: {
            list: 'bg-elevated ring ring-inset ring-default p-0.5',
          },
        },
      },
      compoundVariants: [
        {
          color: 'primary',
          variant: 'pill',
          class: {
            indicator: 'bg-default shadow-xs ring ring-inset ring-default',
            trigger: 'data-[state=active]:text-highlighted',
          },
        },
      ],
    },
  },
})
