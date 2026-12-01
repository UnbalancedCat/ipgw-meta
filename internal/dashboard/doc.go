// Package dashboard implements the internal protocol adapter for the NEU Srun
// self-service dashboard (https://ipgw.neu.edu.cn:8800).
//
// HTML DOM structures, Yii2 GridView column selectors, CSRF tokens, and raw
// wire responses must never cross this package boundary into the public ipgw
// SDK. Callers translate these internal models into stable SDK domain types.
package dashboard
