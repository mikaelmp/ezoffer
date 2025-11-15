const path = require('path');
const CopyPlugin = require('copy-webpack-plugin');
const webpack = require('webpack');

module.exports = (env) => {
  // Determine API URL based on environment
  const API_URL = 
    env.production ? 'https://api.example.com' :
    env.staging ? 'https://staging-api.example.com' :
    'http://localhost:8080';

  const ENVIRONMENT = 
    env.production ? 'production' :
    env.staging ? 'staging' :
    'development';

  console.log(`Building for ${ENVIRONMENT} environment`);
  console.log(`API URL: ${API_URL}`);

  return {
    mode: env.production ? 'production' : 'development',
    devtool: env.production ? false : 'inline-source-map',
    entry: {
      background: './src/background.js',
      content: './src/content.js',
      sidebar: './src/sidebar.js'
    },
    output: {
      path: path.resolve(__dirname, 'dist'),
      filename: '[name].js',
      clean: true
    },
    plugins: [
      new webpack.DefinePlugin({
        'process.env.API_URL': JSON.stringify(API_URL),
        'process.env.ENVIRONMENT': JSON.stringify(ENVIRONMENT)
      }),
      new CopyPlugin({
        patterns: [
          { from: 'manifest.json', to: 'manifest.json' },
          { from: 'src/sidebar.html', to: 'sidebar.html' },
          { from: 'src/sidebar.css', to: 'sidebar.css' },
          { from: 'icons', to: 'icons', noErrorOnMissing: true },
          { from: 'node_modules/pdfjs-dist/build/pdf.worker.min.mjs', to: 'pdf.worker.min.js' }
        ]
      })
    ],
    resolve: {
      extensions: ['.js']
    }
  };
};
