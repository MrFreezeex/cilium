<!-- This file was not reviewed by a human before submission -->

## Wall time (ms per Service)

<details>
<summary>Show matrix (🟠: fewer than 500 EndpointSlice events)</summary>

<table>
  <thead>
    <tr>
      <th rowspan="2">Services</th>
      <th rowspan="2">Backends per Service</th>
      <th colspan="3">ClusterService</th>
      <th colspan="4">ClusterEndpointSlice</th>
    </tr>
    <tr>
      <th>Insert</th><th>Full-port churn</th><th>Delete</th>
      <th>Insert</th><th>Full-port churn</th><th>One-slice port churn</th><th>Delete</th>
    </tr>
  </thead>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">10</th><td>10</td><td>1.085</td><td>1.088</td><td>1.085</td><td>🟠 49.476</td><td>🟠 49.585</td><td>🟠 49.753</td><td>🟠 49.503</td></tr>
    <tr><td>100</td><td>1.434</td><td>1.617</td><td>1.246</td><td>🟠 49.918</td><td>🟠 49.489</td><td>🟠 49.857</td><td>🟠 49.413</td></tr>
    <tr><td>500</td><td>2.607</td><td>2.999</td><td>1.846</td><td>🟠 49.909</td><td>🟠 50.788</td><td>🟠 48.227</td><td>🟠 49.645</td></tr>
    <tr><td>1,000</td><td>4.599</td><td>5.899</td><td>2.689</td><td>🟠 50.565</td><td>🟠 51.092</td><td>🟠 46.619</td><td>🟠 50.732</td></tr>
    <tr><td>2,000</td><td>7.268</td><td>11.213</td><td>4.218</td><td>🟠 51.495</td><td>🟠 52.971</td><td>🟠 42.077</td><td>🟠 51.061</td></tr>
    <tr><td>5,000</td><td>14.785</td><td>25.533</td><td>8.626</td><td>24.038</td><td>29.176</td><td>🟠 31.810</td><td>12.576</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">50</th><td>10</td><td>0.261</td><td>0.283</td><td>0.249</td><td>🟠 9.968</td><td>🟠 9.969</td><td>🟠 9.911</td><td>🟠 9.835</td></tr>
    <tr><td>100</td><td>0.487</td><td>0.620</td><td>0.381</td><td>🟠 9.962</td><td>🟠 10.129</td><td>🟠 9.945</td><td>🟠 9.652</td></tr>
    <tr><td>500</td><td>1.589</td><td>2.402</td><td>0.987</td><td>🟠 10.228</td><td>🟠 10.960</td><td>🟠 8.187</td><td>🟠 10.050</td></tr>
    <tr><td>1,000</td><td>2.808</td><td>4.510</td><td>1.554</td><td>4.478</td><td>5.571</td><td>🟠 7.045</td><td>2.588</td></tr>
    <tr><td>2,000</td><td>5.524</td><td>8.856</td><td>3.172</td><td>6.449</td><td>9.200</td><td>🟠 9.560</td><td>4.127</td></tr>
    <tr><td>5,000</td><td>13.982</td><td>24.059</td><td>8.579</td><td>15.899</td><td>23.674</td><td>🟠 12.238</td><td>13.205</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">100</th><td>10</td><td>0.156</td><td>0.176</td><td>0.142</td><td>🟠 4.929</td><td>🟠 5.027</td><td>🟠 4.958</td><td>🟠 4.955</td></tr>
    <tr><td>100</td><td>0.428</td><td>0.571</td><td>0.286</td><td>🟠 5.000</td><td>🟠 5.143</td><td>🟠 4.966</td><td>🟠 4.689</td></tr>
    <tr><td>500</td><td>1.431</td><td>2.200</td><td>0.810</td><td>2.282</td><td>2.767</td><td>🟠 3.446</td><td>1.329</td></tr>
    <tr><td>1,000</td><td>2.748</td><td>4.533</td><td>1.567</td><td>3.159</td><td>4.575</td><td>🟠 4.856</td><td>2.080</td></tr>
    <tr><td>2,000</td><td>5.398</td><td>8.852</td><td>3.156</td><td>6.043</td><td>9.411</td><td>🟠 4.393</td><td>4.574</td></tr>
    <tr><td>5,000</td><td>14.082</td><td>24.328</td><td>8.768</td><td>13.400</td><td>24.385</td><td>🟠 8.205</td><td>10.800</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="5" scope="rowgroup">500</th><td>10</td><td>0.072</td><td>0.086</td><td>0.055</td><td>0.242</td><td>0.070</td><td>0.089</td><td>0.054</td></tr>
    <tr><td>100</td><td>0.325</td><td>0.483</td><td>0.180</td><td>0.465</td><td>0.558</td><td>0.553</td><td>0.273</td></tr>
    <tr><td>500</td><td>1.363</td><td>2.162</td><td>0.796</td><td>1.790</td><td>2.314</td><td>1.192</td><td>1.207</td></tr>
    <tr><td>1,000</td><td>2.763</td><td>4.465</td><td>1.708</td><td>2.697</td><td>4.535</td><td>1.604</td><td>2.187</td></tr>
    <tr><td>2,000</td><td>5.721</td><td>9.416</td><td>3.766</td><td>5.285</td><td>9.677</td><td>2.743</td><td>4.278</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="4" scope="rowgroup">1,000</th><td>10</td><td>0.061</td><td>0.075</td><td>0.045</td><td>0.131</td><td>0.063</td><td>0.065</td><td>0.037</td></tr>
    <tr><td>100</td><td>0.300</td><td>0.483</td><td>0.157</td><td>0.326</td><td>0.468</td><td>0.462</td><td>0.224</td></tr>
    <tr><td>500</td><td>1.378</td><td>2.238</td><td>0.848</td><td>1.355</td><td>2.361</td><td>0.942</td><td>1.126</td></tr>
    <tr><td>1,000</td><td>2.859</td><td>4.622</td><td>1.843</td><td>2.659</td><td>4.825</td><td>1.518</td><td>2.154</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">5,000</th><td>10</td><td>0.049</td><td>0.065</td><td>0.033</td><td>0.047</td><td>0.055</td><td>0.060</td><td>0.049</td></tr>
    <tr><td>100</td><td>0.294</td><td>0.482</td><td>0.173</td><td>0.280</td><td>0.496</td><td>0.538</td><td>0.234</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">10,000</th><td>10</td><td>0.047</td><td>0.064</td><td>0.032</td><td>0.043</td><td>0.059</td><td>0.060</td><td>0.032</td></tr>
    <tr><td>100</td><td>0.308</td><td>0.494</td><td>0.187</td><td>0.293</td><td>0.538</td><td>0.578</td><td>0.250</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="1" scope="rowgroup">50,000</th><td>10</td><td>0.047</td><td>0.071</td><td>0.034</td><td>0.039</td><td>0.062</td><td>0.067</td><td>0.036</td></tr>
  </tbody>
</table>

</details>

## Total wall time (ms)

<details>
<summary>Show matrix (🟠: fewer than 500 EndpointSlice events)</summary>

<table>
  <thead>
    <tr>
      <th rowspan="2">Services</th>
      <th rowspan="2">Backends per Service</th>
      <th colspan="3">ClusterService</th>
      <th colspan="4">ClusterEndpointSlice</th>
    </tr>
    <tr>
      <th>Insert</th><th>Full-port churn</th><th>Delete</th>
      <th>Insert</th><th>Full-port churn</th><th>One-slice port churn</th><th>Delete</th>
    </tr>
  </thead>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">10</th><td>10</td><td>10.850</td><td>10.884</td><td>10.852</td><td>🟠 494.759</td><td>🟠 495.855</td><td>🟠 497.533</td><td>🟠 495.034</td></tr>
    <tr><td>100</td><td>14.336</td><td>16.173</td><td>12.457</td><td>🟠 499.177</td><td>🟠 494.890</td><td>🟠 498.573</td><td>🟠 494.130</td></tr>
    <tr><td>500</td><td>26.074</td><td>29.985</td><td>18.457</td><td>🟠 499.086</td><td>🟠 507.882</td><td>🟠 482.273</td><td>🟠 496.450</td></tr>
    <tr><td>1,000</td><td>45.991</td><td>58.995</td><td>26.889</td><td>🟠 505.653</td><td>🟠 510.920</td><td>🟠 466.193</td><td>🟠 507.325</td></tr>
    <tr><td>2,000</td><td>72.683</td><td>112.126</td><td>42.176</td><td>🟠 514.952</td><td>🟠 529.711</td><td>🟠 420.770</td><td>🟠 510.614</td></tr>
    <tr><td>5,000</td><td>147.847</td><td>255.331</td><td>86.261</td><td>240.380</td><td>291.759</td><td>🟠 318.103</td><td>125.756</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">50</th><td>10</td><td>13.067</td><td>14.128</td><td>12.452</td><td>🟠 498.385</td><td>🟠 498.459</td><td>🟠 495.569</td><td>🟠 491.765</td></tr>
    <tr><td>100</td><td>24.343</td><td>31.023</td><td>19.069</td><td>🟠 498.100</td><td>🟠 506.425</td><td>🟠 497.259</td><td>🟠 482.590</td></tr>
    <tr><td>500</td><td>79.425</td><td>120.106</td><td>49.372</td><td>🟠 511.387</td><td>🟠 548.023</td><td>🟠 409.352</td><td>🟠 502.502</td></tr>
    <tr><td>1,000</td><td>140.400</td><td>225.500</td><td>77.696</td><td>223.901</td><td>278.536</td><td>🟠 352.269</td><td>129.377</td></tr>
    <tr><td>2,000</td><td>276.196</td><td>442.791</td><td>158.596</td><td>322.471</td><td>460.024</td><td>🟠 478.013</td><td>206.359</td></tr>
    <tr><td>5,000</td><td>699.107</td><td>1,202.965</td><td>428.952</td><td>794.969</td><td>1,183.684</td><td>🟠 611.900</td><td>660.266</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">100</th><td>10</td><td>15.602</td><td>17.588</td><td>14.219</td><td>🟠 492.867</td><td>🟠 502.719</td><td>🟠 495.844</td><td>🟠 495.459</td></tr>
    <tr><td>100</td><td>42.824</td><td>57.130</td><td>28.601</td><td>🟠 500.017</td><td>🟠 514.288</td><td>🟠 496.641</td><td>🟠 468.865</td></tr>
    <tr><td>500</td><td>143.130</td><td>220.019</td><td>81.046</td><td>228.208</td><td>276.703</td><td>🟠 344.645</td><td>132.920</td></tr>
    <tr><td>1,000</td><td>274.787</td><td>453.331</td><td>156.748</td><td>315.934</td><td>457.517</td><td>🟠 485.598</td><td>207.950</td></tr>
    <tr><td>2,000</td><td>539.756</td><td>885.153</td><td>315.570</td><td>604.318</td><td>941.146</td><td>🟠 439.344</td><td>457.361</td></tr>
    <tr><td>5,000</td><td>1,408.188</td><td>2,432.770</td><td>876.783</td><td>1,339.971</td><td>2,438.502</td><td>🟠 820.497</td><td>1,080.011</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="5" scope="rowgroup">500</th><td>10</td><td>35.977</td><td>43.097</td><td>27.373</td><td>121.117</td><td>34.971</td><td>44.425</td><td>26.765</td></tr>
    <tr><td>100</td><td>162.319</td><td>241.492</td><td>89.807</td><td>232.474</td><td>279.186</td><td>276.443</td><td>136.501</td></tr>
    <tr><td>500</td><td>681.575</td><td>1,080.987</td><td>398.113</td><td>895.018</td><td>1,157.072</td><td>595.808</td><td>603.725</td></tr>
    <tr><td>1,000</td><td>1,381.351</td><td>2,232.598</td><td>853.790</td><td>1,348.421</td><td>2,267.367</td><td>802.061</td><td>1,093.382</td></tr>
    <tr><td>2,000</td><td>2,860.344</td><td>4,707.773</td><td>1,883.059</td><td>2,642.744</td><td>4,838.684</td><td>1,371.346</td><td>2,139.018</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="4" scope="rowgroup">1,000</th><td>10</td><td>60.852</td><td>74.789</td><td>45.445</td><td>130.807</td><td>63.066</td><td>65.017</td><td>37.451</td></tr>
    <tr><td>100</td><td>299.710</td><td>483.004</td><td>157.280</td><td>325.888</td><td>467.894</td><td>462.001</td><td>223.927</td></tr>
    <tr><td>500</td><td>1,377.906</td><td>2,237.508</td><td>848.472</td><td>1,354.575</td><td>2,361.034</td><td>941.792</td><td>1,126.114</td></tr>
    <tr><td>1,000</td><td>2,858.891</td><td>4,622.270</td><td>1,843.044</td><td>2,659.008</td><td>4,824.853</td><td>1,518.385</td><td>2,154.094</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">5,000</th><td>10</td><td>247.179</td><td>322.889</td><td>163.093</td><td>232.513</td><td>276.279</td><td>301.306</td><td>245.359</td></tr>
    <tr><td>100</td><td>1,469.831</td><td>2,412.261</td><td>866.777</td><td>1,398.730</td><td>2,478.153</td><td>2,689.676</td><td>1,167.971</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">10,000</th><td>10</td><td>474.350</td><td>638.633</td><td>321.412</td><td>432.504</td><td>588.207</td><td>595.554</td><td>315.100</td></tr>
    <tr><td>100</td><td>3,075.449</td><td>4,937.043</td><td>1,868.811</td><td>2,930.613</td><td>5,382.370</td><td>5,782.733</td><td>2,501.589</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="1" scope="rowgroup">50,000</th><td>10</td><td>2,328.581</td><td>3,525.609</td><td>1,715.530</td><td>1,954.558</td><td>3,094.720</td><td>3,354.199</td><td>1,776.906</td></tr>
  </tbody>
</table>

</details>

## Wall time change: ClusterEndpointSlice vs ClusterService (%)

<details>
<summary>Show matrix (🟠: fewer than 500 EndpointSlice events)</summary>

<table>
  <thead>
    <tr><th>Services</th><th>Backends per Service</th><th>Insert</th><th>Full-port churn</th><th>Delete</th><th>One-slice port churn vs legacy full-port churn</th></tr>
  </thead>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">10</th><td>10</td><td>🟠 +4,460%</td><td>🟠 +4,456%</td><td>🟠 +4,462%</td><td>🟠 +4,471%</td></tr>
    <tr><td>100</td><td>🟠 +3,382%</td><td>🟠 +2,960%</td><td>🟠 +3,867%</td><td>🟠 +2,983%</td></tr>
    <tr><td>500</td><td>🟠 +1,814%</td><td>🟠 +1,594%</td><td>🟠 +2,590%</td><td>🟠 +1,508%</td></tr>
    <tr><td>1,000</td><td>🟠 +999%</td><td>🟠 +766%</td><td>🟠 +1,787%</td><td>🟠 +690%</td></tr>
    <tr><td>2,000</td><td>🟠 +608%</td><td>🟠 +372%</td><td>🟠 +1,111%</td><td>🟠 +275%</td></tr>
    <tr><td>5,000</td><td>+63%</td><td>+14%</td><td>+46%</td><td>🟠 +25%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">50</th><td>10</td><td>🟠 +3,714%</td><td>🟠 +3,428%</td><td>🟠 +3,849%</td><td>🟠 +3,408%</td></tr>
    <tr><td>100</td><td>🟠 +1,946%</td><td>🟠 +1,532%</td><td>🟠 +2,431%</td><td>🟠 +1,503%</td></tr>
    <tr><td>500</td><td>🟠 +544%</td><td>🟠 +356%</td><td>🟠 +918%</td><td>🟠 +241%</td></tr>
    <tr><td>1,000</td><td>+59%</td><td>+24%</td><td>+67%</td><td>🟠 +56%</td></tr>
    <tr><td>2,000</td><td>+17%</td><td>+4%</td><td>+30%</td><td>🟠 +8%</td></tr>
    <tr><td>5,000</td><td>+14%</td><td>-2%</td><td>+54%</td><td>🟠 -49%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">100</th><td>10</td><td>🟠 +3,059%</td><td>🟠 +2,758%</td><td>🟠 +3,384%</td><td>🟠 +2,719%</td></tr>
    <tr><td>100</td><td>🟠 +1,068%</td><td>🟠 +800%</td><td>🟠 +1,539%</td><td>🟠 +769%</td></tr>
    <tr><td>500</td><td>+59%</td><td>+26%</td><td>+64%</td><td>🟠 +57%</td></tr>
    <tr><td>1,000</td><td>+15%</td><td>+1%</td><td>+33%</td><td>🟠 +7%</td></tr>
    <tr><td>2,000</td><td>+12%</td><td>+6%</td><td>+45%</td><td>🟠 -50%</td></tr>
    <tr><td>5,000</td><td>-5%</td><td>0%</td><td>+23%</td><td>🟠 -66%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="5" scope="rowgroup">500</th><td>10</td><td>+237%</td><td>-19%</td><td>-2%</td><td>+3%</td></tr>
    <tr><td>100</td><td>+43%</td><td>+16%</td><td>+52%</td><td>+14%</td></tr>
    <tr><td>500</td><td>+31%</td><td>+7%</td><td>+52%</td><td>-45%</td></tr>
    <tr><td>1,000</td><td>-2%</td><td>+2%</td><td>+28%</td><td>-64%</td></tr>
    <tr><td>2,000</td><td>-8%</td><td>+3%</td><td>+14%</td><td>-71%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="4" scope="rowgroup">1,000</th><td>10</td><td>+115%</td><td>-16%</td><td>-18%</td><td>-13%</td></tr>
    <tr><td>100</td><td>+9%</td><td>-3%</td><td>+42%</td><td>-4%</td></tr>
    <tr><td>500</td><td>-2%</td><td>+6%</td><td>+33%</td><td>-58%</td></tr>
    <tr><td>1,000</td><td>-7%</td><td>+4%</td><td>+17%</td><td>-67%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">5,000</th><td>10</td><td>-6%</td><td>-14%</td><td>+50%</td><td>-7%</td></tr>
    <tr><td>100</td><td>-5%</td><td>+3%</td><td>+35%</td><td>+12%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">10,000</th><td>10</td><td>-9%</td><td>-8%</td><td>-2%</td><td>-7%</td></tr>
    <tr><td>100</td><td>-5%</td><td>+9%</td><td>+34%</td><td>+17%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="1" scope="rowgroup">50,000</th><td>10</td><td>-16%</td><td>-12%</td><td>+4%</td><td>-5%</td></tr>
  </tbody>
</table>

</details>

## Process CPU change: ClusterEndpointSlice vs ClusterService (%)

<details>
<summary>Show matrix (🟠: fewer than 500 EndpointSlice events)</summary>

<table>
  <thead>
    <tr><th>Services</th><th>Backends per Service</th><th>Insert</th><th>Full-port churn</th><th>Delete</th><th>One-slice port churn vs legacy full-port churn</th></tr>
  </thead>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">10</th><td>10</td><td>🟠 +798%</td><td>🟠 +916%</td><td>🟠 +1,043%</td><td>🟠 +877%</td></tr>
    <tr><td>100</td><td>🟠 +208%</td><td>🟠 +150%</td><td>🟠 +369%</td><td>🟠 +172%</td></tr>
    <tr><td>500</td><td>🟠 +36%</td><td>🟠 +48%</td><td>🟠 +94%</td><td>🟠 -9%</td></tr>
    <tr><td>1,000</td><td>🟠 -33%</td><td>🟠 -13%</td><td>🟠 +39%</td><td>🟠 -58%</td></tr>
    <tr><td>2,000</td><td>🟠 -16%</td><td>🟠 -42%</td><td>🟠 -2%</td><td>🟠 -83%</td></tr>
    <tr><td>5,000</td><td>-9%</td><td>-9%</td><td>-16%</td><td>🟠 -86%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">50</th><td>10</td><td>🟠 +367%</td><td>🟠 +283%</td><td>🟠 +461%</td><td>🟠 +330%</td></tr>
    <tr><td>100</td><td>🟠 +49%</td><td>🟠 +35%</td><td>🟠 +85%</td><td>🟠 +45%</td></tr>
    <tr><td>500</td><td>🟠 -8%</td><td>🟠 -37%</td><td>🟠 -3%</td><td>🟠 -77%</td></tr>
    <tr><td>1,000</td><td>-17%</td><td>-11%</td><td>-9%</td><td>🟠 -81%</td></tr>
    <tr><td>2,000</td><td>-11%</td><td>-7%</td><td>-9%</td><td>🟠 -84%</td></tr>
    <tr><td>5,000</td><td>-11%</td><td>-8%</td><td>-6%</td><td>🟠 -88%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="6" scope="rowgroup">100</th><td>10</td><td>🟠 +137%</td><td>🟠 +157%</td><td>🟠 +219%</td><td>🟠 +157%</td></tr>
    <tr><td>100</td><td>🟠 -33%</td><td>🟠 -4%</td><td>🟠 +19%</td><td>🟠 -3%</td></tr>
    <tr><td>500</td><td>-15%</td><td>-5%</td><td>-7%</td><td>🟠 -77%</td></tr>
    <tr><td>1,000</td><td>-19%</td><td>-11%</td><td>-10%</td><td>🟠 -83%</td></tr>
    <tr><td>2,000</td><td>-13%</td><td>-7%</td><td>-5%</td><td>🟠 -87%</td></tr>
    <tr><td>5,000</td><td>-11%</td><td>-6%</td><td>-3%</td><td>🟠 -89%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="5" scope="rowgroup">500</th><td>10</td><td>-45%</td><td>-62%</td><td>-14%</td><td>-50%</td></tr>
    <tr><td>100</td><td>-20%</td><td>-33%</td><td>-12%</td><td>-47%</td></tr>
    <tr><td>500</td><td>-12%</td><td>-5%</td><td>-3%</td><td>-78%</td></tr>
    <tr><td>1,000</td><td>-9%</td><td>-5%</td><td>-2%</td><td>-85%</td></tr>
    <tr><td>2,000</td><td>-9%</td><td>-5%</td><td>-1%</td><td>-89%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="4" scope="rowgroup">1,000</th><td>10</td><td>-20%</td><td>-50%</td><td>-22%</td><td>-49%</td></tr>
    <tr><td>100</td><td>-10%</td><td>-11%</td><td>0%</td><td>-42%</td></tr>
    <tr><td>500</td><td>-12%</td><td>0%</td><td>+1%</td><td>-80%</td></tr>
    <tr><td>1,000</td><td>-9%</td><td>-2%</td><td>+1%</td><td>-86%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">5,000</th><td>10</td><td>-31%</td><td>-10%</td><td>-2%</td><td>-7%</td></tr>
    <tr><td>100</td><td>-10%</td><td>-9%</td><td>+12%</td><td>0%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="2" scope="rowgroup">10,000</th><td>10</td><td>-31%</td><td>-15%</td><td>-2%</td><td>-13%</td></tr>
    <tr><td>100</td><td>-6%</td><td>-5%</td><td>+17%</td><td>+2%</td></tr>
  </tbody>
  <tbody>
    <tr><th rowspan="1" scope="rowgroup">50,000</th><td>10</td><td>-33%</td><td>-36%</td><td>-36%</td><td>-30%</td></tr>
  </tbody>
</table>

</details>
