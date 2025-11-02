// tailwind.config.js
module.exports = {
  content: ['./src/**/*.{html,ts}'],
  safelist: [
    { pattern: /bg-(red|blue|green|purple|yellow)-(100|200|300|400|500)/ },
    { pattern: /border-(red|blue|green|purple|yellow)-(100|200|300|400|500)/ },
  ],
};
