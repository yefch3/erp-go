import { uiText } from '../i18n'

export function paymentTermOptions() {
  return [
    'T/T',
    uiText('presets.advance'),
    uiText('presets.credit'),
    uiText('sourcingDetail.businessValues.cashOnDelivery'),
    uiText('sourcingDetail.businessValues.monthly30'),
    uiText('sourcingDetail.businessValues.monthly60'),
  ]
}

export function suggestPaymentTerms(query: string, done: (items: {value: string}[]) => void) {
 const search = query.trim().toLocaleLowerCase()
 done(paymentTermOptions().filter(term => term.toLocaleLowerCase().includes(search)).map(value => ({value})))
}
