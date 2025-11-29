const fs = require('fs');
const path = require('path');
require('dotenv').config();  // npm install dotenv

const htmlPath = path.join(__dirname, 'frontend', 'index.html');
let html = fs.readFileSync(htmlPath, 'utf8');
html = html.replace('__API_URL_PLACEHOLDER__', process.env.VITE_API_URL || 'default');
fs.writeFileSync(htmlPath, html);

