// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require('eslint/config');
const expoConfig = require('eslint-config-expo/flat');

module.exports = defineConfig([
  expoConfig,
  {
    ignores: ['dist/*'],
  },
  {
    // El análisis de SVG en texto de react-native-svg usa css-select/domutils
    // con advertencias abiertas (scripts/npm-audit-allowlist.json). La
    // excepción solo vale mientras la app dibuje con componentes.
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [
            {
              name: 'react-native-svg',
              importNames: ['SvgXml', 'SvgUri', 'SvgCss', 'SvgCssUri', 'LocalSvg', 'WithLocalSvg', 'SvgFromXml', 'SvgFromUri'],
              message: 'Dibuja con componentes (<Path>, <Rect>…): el análisis de SVG en texto tiene advertencias de seguridad abiertas.',
            },
          ],
        },
      ],
    },
  },
]);
