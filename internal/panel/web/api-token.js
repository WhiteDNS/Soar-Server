'use strict';
window.panelApiToken=(()=>{
 const field=$('api-token-value');
 function status(configured){$('api-token-status').textContent=configured?panelText('توکن API فعال است.'):panelText('توکن API ساخته نشده است.');$('api-token-revoke').disabled=!configured;}
 async function load(){field.value='';field.hidden=true;const session=csrf;try{const v=await api('/api-token');if(csrf===session)status(v.configured);}catch(e){if(csrf===session)$('api-token-status').textContent=message(e);}}
 $('api-token-create').onclick=e=>withButton(e.currentTarget,async()=>{
  if(!await confirmAction(panelText('ساخت توکن جدید'),panelText('توکن قبلی، اگر وجود دارد، فوراً باطل می‌شود. توکن جدید فقط همین یک بار نمایش داده می‌شود.')))return;
  const v=await api('/api-token','POST');field.value=v.token;field.hidden=false;field.select();status(true);
 });
 $('api-token-revoke').onclick=e=>withButton(e.currentTarget,async()=>{
  if(!await confirmAction(panelText('باطل کردن توکن'),panelText('پنل اصلی یا سیستم فروشی که از این توکن استفاده می‌کند دیگر به این سرور دسترسی ندارد.')))return;
  await api('/api-token','DELETE');field.value='';field.hidden=true;status(false);
 });
 return {load};
})();
