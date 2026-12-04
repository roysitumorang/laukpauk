{{ flashSession.output() }}
{{ tag.form(['action': action, 'enctype': 'multipart/form-data']) }}
	<table class="table table-striped">
		<tr>
			<td bgcolor="#e5f2ff">
				Password Baru (*) :<br>
				{{ tag.inputPassword('new_password', null, ['size': 20, 'placeholder': 'Password baru']) }}
				{% if user.id %}
					<br><i>Kosongkan jika Anda tidak ingin mengubah password lama</i>
				{% endif %}
			</td>
		</tr>
		<tr>
			<td bgcolor="#e5f2ff">
				Password Baru Sekali Lagi (*):<br>
				{{ tag.inputPassword('new_password_confirmation', null, ['size': 20, 'placeholder': 'Password baru sekali lagi']) }}
				{% if user.id %}
					<br><i>Kosongkan jika Anda tidak ingin mengubah password lama</i>
				{% endif %}
			</td>
		</tr>
		<tr>
			<td>
				Role (*) :<br>
				{% for role in roles %}
					{{ tag.inputRadio('role_id', role.id, ['checked': role.id == user.roleId ? true: null, 'id': 'role_id_' ~ role.id]) }} {{ role.name }}&nbsp;&nbsp;
				{% endfor %}
			</td>
		</tr>
		<tr>
			<td>
				Nama (*) :<br>
				{{ tag.inputText('name', user.name, ['size': 50, 'placeholder': 'Nama']) }}
			</td>
		</tr>
		<tr>
			<td>
				Nomor HP (*) :<br>
				{{ tag.inputText('mobile_phone', user.mobilePhone, ['size': 15, 'placeholder': 'Nomor HP']) }}
			</td>
		</tr>
		<tr>
			<td>
				Nama Toko (* untuk merchant) :<br>
				{{ tag.inputText('company', user.company, ['size': 50, 'placeholder': 'Nama toko']) }}
			</td>
		</tr>
		<tr>
			<td>
				Catatan Penjual (untuk merchant) :<br>
				{{ tag.inputTextarea('merchant_note', user.merchantNote, ['cols': 50, 'rows': 5, 'placeholder': 'Catatan penjual']) }}
			</td>
		</tr>
		<tr>
			<td>
				Minimal Order (untuk merchant) :<br>
				{{ tag.inputText('minimum_purchase', user.minimumPurchase, ['size': 20, 'placeholder': 'Minimal order']) }}
			</td>
		</tr>
		<tr>
			<td>
				Biaya Administrasi (untuk merchant) :<br>
				{{ tag.inputText('admin_fee', user.adminFee, ['size': 20, 'placeholder': 'Biaya administrasi']) }}
			</td>
		</tr>
		<tr>
			<td>
				Jumlah Akumulasi Dikenai Biaya Administrasi (untuk merchant) :<br>
				{{ tag.inputText('accumulation_divisor', user.accumulationDivisor, ['size': 20, 'placeholder': 'Jumlah Akumulasi Dikenai Biaya Administrasi']) }}
			</td>
		</tr>
		<tr>
			<td>
				Jarak pengiriman maksimal (untuk merchant) :<br>
				{{ tag.inputText('delivery_max_distance', user.deliveryMaxDistance, ['size': 20, 'placeholder': 'Jarak pengiriman maksimal']) }}
			</td>
		</tr>
		<tr>
			<td>
				Jarak pengiriman gratis (untuk merchant) :<br>
				{{ tag.inputText('delivery_free_distance', user.deliveryFreeDistance, ['size': 20, 'placeholder': 'Jarak pengiriman gratis']) }}
			</td>
		</tr>
		<tr>
			<td>
				Tarif pengiriman per KM (untuk merchant) :<br>
				{{ tag.inputText('delivery_rate', user.deliveryRate, ['size': 20, 'placeholder': 'Tarif pengiriman per KM']) }}
			</td>
		</tr>
		{% if user.role and user.role.name == 'Merchant' %}
		<tr>
			<td>
				Deposit (untuk merchant) :<br>
				{{ tag.inputText('deposit', user.deposit, ['size': 20, 'placeholder': 'Deposit']) }}
			</td>
		</tr>
		{% endif %}
		<tr>
			<td>
				Jenis Kelamin :<br>
				{% for gender in genders %}
					{{ tag.inputRadio('gender', gender, ['checked': user.gender == gender ? true : null, 'id': 'gender_' ~ gender]) }} {{ gender }}&nbsp;&nbsp;
				{% endfor %}
			</td>
		</tr>
		<tr>
			<td>
				Tanggal Lahir :<br>
				{{ tag.inputDate('date_of_birth', user.dateOfBirth, ['class': 'form-control form-30']) }}
			</td>
		</tr>
		<tr>
			<td>
				Email :<br>
				{{ tag.inputText('email', user.email, ['size': 50, 'placeholder': 'Email']) }}
			</td>
		</tr>
		<tr>
			<td>
				Alamat :<br>
				{{ tag.inputTextarea('address', user.address, ['cols': 50, 'rows': 5, 'placeholder': 'Alamat']) }}
			</td>
		</tr>
		<tr>
			<td>
				Propinsi (*) :<br>
				{{ tag.selectField('province_id', provinces, provinceId, [], ['id', 'name'], '- propinsi -') }}
			</td>
		</tr>
		<tr>
			<td>
				Kabupaten / Kota (*) :<br>
				{{ tag.selectField('city_id', cities, cityId, [], ['id', 'name'], '- kabupaten / kota -') }}
			</td>
		</tr>
		<tr>
			<td>
				Kecamatan (*) :<br>
				{{ tag.selectField('subdistrict_id', subdistricts, subdistrictId, [], ['id', 'name'], '- kecamatan -') }}
			</td>
		</tr>
		<tr>
			<td>
				Kelurahan (*) :<br>
				{{ tag.selectField('village_id', villages, user.villageId, [], ['id', 'name'], '- kelurahan -') }}
			</td>
		</tr>
		<tr>
			<td>
				Hari Operasional (* untuk merchant) :<br>
				{{ tag.inputCheckbox('open_on_sunday', 1, ['checked': user.openOnSunday ? true : null]) }} Minggu&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_monday', 1, ['checked': user.openOnMonday ? true : null]) }} Senin&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_tuesday', 1, ['checked': user.openOnTuesday ? true : null]) }} Selasa&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_wednesday', 1, ['checked': user.openOnWednesday ? true : null]) }} Rabu&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_thursday', 1, ['checked': user.openOnThursday ? true : null]) }} Kamis&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_friday', 1, ['checked': user.openOnFriday ? true : null]) }} Jumat&nbsp;&nbsp;
				{{ tag.inputCheckbox('open_on_saturday', 1, ['checked': user.openOnSaturday ? true : null]) }} Sabtu
			</td>
		</tr>
		<tr>
			<td>
				Jam Operasional (* untuk merchant) :<br>
				Buka
				{{ tag.selectField('business_opening_hour', businessHours, user.businessOpeningHour, [], null, '') }}
				- Tutup
				{{ tag.selectField('business_closing_hour', businessHours, user.businessClosingHour, [], null, '') }}
			</td>
		</tr>
		<tr>
			<td>
				Jam Pengantaran (* untuk merchant) :<br>
				{% for hour, label in businessHours %}
					{{ tag.inputCheckbox('delivery_hours[]', hour, ['checked': user.deliveryHours and in_array(hour, user.deliveryHours) ? true : null]) }} {{ label }}&nbsp;&nbsp;
				{% endfor %}
			</td>
		</tr>
		{% if user.id %}
		<tr>
			<td>
				Registration Date:<br>
				{{ user.createdAt }}
			</td>
		</tr>
		<tr>
			<td>
				Kode Aktivasi:<br>
				{{ user.activationToken }}
			</td>
		</tr>
		{% endif %}
		<tr>
			<td>
				Avatar:<br>
				<input type="file" name="new_avatar" size="30">
				{% if user.avatar %}
					<br><img src="/assets/image/{{ user.avatar }}" border="0"><br>
					<a href="javascript:void(0)" data-id="{{ user.id }}" class="main delete-avatar" title="Delete Avatar">Delete Avatar</a>
				{% endif %}
			</td>
		</tr>
		{% if user.activatedAt %}
		<tr>
			<td>
				Tanggal Aktif:<br>
				{{ user.activatedAt }}
			</td>
		</tr>
		{% endif %}
		{% if user.id %}
		<tr>
			<td>
				Registration IP:<br>
				{{ user.registrationIp }}
			</td>
		</tr>
		{% endif %}
		<tr>
			<td>
				<button type="submit" class="btn btn-primary">SIMPAN</button>
			</td>
		</tr>
	</table>
{{ tag.close('form') }}
<script>
	let city = document.querySelector('#city_id'), subdistrict = document.querySelector('#subdistrict_id'), village = document.querySelector('#village_id');
	document.querySelector('#province_id').addEventListener('change', event => {
		city.options.length = 1,
		subdistrict.options.length = 1,
		village.options.length = 1,
		event.target.value && fetch('/admin/users/cities/' + event.target.value, { credentials: 'include' }).then(response => response.json()).then(items => {
			items.forEach(item => {
				let option = document.createElement('option');
				option.value = item.id,
				option.appendChild(document.createTextNode(item.name)),
				city.appendChild(option)
			})
		})
	}, false),
	city.addEventListener('change', event => {
		subdistrict.options.length = 1,
		village.options.length = 1,
		event.target.value && fetch('/admin/users/subdistricts/' + event.target.value, { credentials: 'include' }).then(response => response.json()).then(items => {
			items.forEach(item => {
				let option = document.createElement('option');
				option.value = item.id,
				option.appendChild(document.createTextNode(item.name)),
				subdistrict.appendChild(option)
			})
		})
	}, false),
	subdistrict.addEventListener('change', event => {
		village.options.length = 1,
		event.target.value && fetch('/admin/users/villages/' + event.target.value, { credentials: 'include' }).then(response => response.json()).then(items => {
			items.forEach(item => {
				let option = document.createElement('option');
				option.value = item.id,
				option.appendChild(document.createTextNode(item.name)),
				village.appendChild(option)
			})
		})
	}, false),
	document.querySelector('.delete-avatar').addEventListener('click', event => {
		if (confirm('Anda yakin menghapus gambar ini ?')) {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/users/' + avatar.dataset.id + '/delete_avatar',
			document.body.appendChild(form),
			form.submit()
		}
	}, false)
</script>
