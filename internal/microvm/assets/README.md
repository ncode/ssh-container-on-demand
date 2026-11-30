The empty `bootstrap` file lets ordinary Go builds and tests compile without a generated guest. Each service release embeds its own compiled Linux guest through a private Go build overlay.
