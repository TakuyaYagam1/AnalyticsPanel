import js from "@eslint/js";

export default [
  js.configs.recommended,
  {
    files: ["src/**/*.js"],
    languageOptions: {
      ecmaVersion: 2024,
      sourceType: "module",
      globals: {
        document: "readonly",
        fetch: "readonly",
        Intl: "readonly",
        Option: "readonly",
        window: "readonly"
      }
    }
  }
];
