{{ flashSession.output() }}
{{ tag.form(['action': action, 'enctype': 'multipart/form-data']) }}
	<div class="mb-3">
		<label class="form-label fw-semibold">Password Baru <span class="text-danger">*</span></label>
		{{ tag.inputPassword('new_password', null, ['class': 'form-control', 'placeholder': 'Password baru']) }}
		{% if user.id %}
			<div class="form-text">Kosongkan jika Anda tidak ingin mengubah password lama</div>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Password Baru Sekali Lagi <span class="text-danger">*</span></label>
		{{ tag.inputPassword('new_password_confirmation', null, ['class': 'form-control', 'placeholder': 'Password baru sekali lagi']) }}
		{% if user.id %}
			<div class="form-text">Kosongkan jika Anda tidak ingin mengubah password lama</div>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Role <span class="text-danger">*</span></label>
		{% for role in roles %}
			<label class="form-check form-check-inline">{{ tag.inputRadio('role_id', role.id, ['class': 'form-check-input', 'checked': role.id == user.roleId ? true: null, 'id': 'role_id_' ~ role.id]) }} <span class="form-check-label">{{ role.name }}</span></label>
		{% endfor %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama <span class="text-danger">*</span></label>
		{{ tag.inputText('name', user.name, ['class': 'form-control', 'placeholder': 'Nama']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nomor HP <span class="text-danger">*</span></label>
		{{ tag.inputText('mobile_phone', user.mobilePhone, ['class': 'form-control', 'placeholder': 'Nomor HP']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama Toko (<span class="text-danger">*</span> untuk merchant)</label>
		{{ tag.inputText('company', user.company, ['class': 'form-control', 'placeholder': 'Nama toko']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Catatan Penjual (untuk merchant)</label>
		{{ tag.inputTextarea('merchant_note', user.merchantNote, ['class': 'form-control', 'rows': 5, 'placeholder': 'Catatan penjual']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Minimal Order (untuk merchant)</label>
		{{ tag.inputText('minimum_purchase', user.minimumPurchase, ['class': 'form-control', 'placeholder': 'Minimal order']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Biaya Administrasi (untuk merchant)</label>
		{{ tag.inputText('admin_fee', user.adminFee, ['class': 'form-control', 'placeholder': 'Biaya administrasi']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jumlah Akumulasi Dikenai Biaya Administrasi (untuk merchant)</label>
		{{ tag.inputText('accumulation_divisor', user.accumulationDivisor, ['class': 'form-control', 'placeholder': 'Jumlah Akumulasi Dikenai Biaya Administrasi']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jarak pengiriman maksimal (untuk merchant)</label>
		{{ tag.inputText('delivery_max_distance', user.deliveryMaxDistance, ['class': 'form-control', 'placeholder': 'Jarak pengiriman maksimal']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jarak pengiriman gratis (untuk merchant)</label>
		{{ tag.inputText('delivery_free_distance', user.deliveryFreeDistance, ['class': 'form-control', 'placeholder': 'Jarak pengiriman gratis']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tarif pengiriman per KM (untuk merchant)</label>
		{{ tag.inputText('delivery_rate', user.deliveryRate, ['class': 'form-control', 'placeholder': 'Tarif pengiriman per KM']) }}
	</div>
	{% if user.role and user.role.name == 'Merchant' %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Deposit (untuk merchant)</label>
		{{ tag.inputText('deposit', user.deposit, ['class': 'form-control', 'placeholder': 'Deposit']) }}
	</div>
	{% endif %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Jenis Kelamin</label>
		{% for gender in genders %}
			<label class="form-check form-check-inline">{{ tag.inputRadio('gender', gender, ['class': 'form-check-input', 'checked': user.gender == gender ? true : null, 'id': 'gender_' ~ gender]) }} <span class="form-check-label">{{ gender }}</span></label>
		{% endfor %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Lahir</label>
		{{ tag.inputDate('date_of_birth', user.dateOfBirth, ['class': 'form-control form-30']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Email</label>
		{{ tag.inputText('email', user.email, ['class': 'form-control', 'placeholder': 'Email']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Alamat</label>
		{{ tag.inputTextarea('address', user.address, ['class': 'form-control', 'rows': 5, 'placeholder': 'Alamat']) }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Propinsi <span class="text-danger">*</span></label>
		{{ tag.selectField('province_id', provinces, provinceId, ['class': 'form-select'], ['id', 'name'], '- propinsi -') }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kabupaten / Kota <span class="text-danger">*</span></label>
		{{ tag.selectField('city_id', cities, cityId, ['class': 'form-select'], ['id', 'name'], '- kabupaten / kota -') }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kecamatan <span class="text-danger">*</span></label>
		{{ tag.selectField('subdistrict_id', subdistricts, subdistrictId, ['class': 'form-select'], ['id', 'name'], '- kecamatan -') }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kelurahan <span class="text-danger">*</span></label>
		{{ tag.selectField('village_id', villages, user.villageId, ['class': 'form-select'], ['id', 'name'], '- kelurahan -') }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Hari Operasional (<span class="text-danger">*</span> untuk merchant)</label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_sunday', 1, ['class': 'form-check-input', 'checked': user.openOnSunday ? true : null]) }} <span class="form-check-label">Minggu</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_monday', 1, ['class': 'form-check-input', 'checked': user.openOnMonday ? true : null]) }} <span class="form-check-label">Senin</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_tuesday', 1, ['class': 'form-check-input', 'checked': user.openOnTuesday ? true : null]) }} <span class="form-check-label">Selasa</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_wednesday', 1, ['class': 'form-check-input', 'checked': user.openOnWednesday ? true : null]) }} <span class="form-check-label">Rabu</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_thursday', 1, ['class': 'form-check-input', 'checked': user.openOnThursday ? true : null]) }} <span class="form-check-label">Kamis</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_friday', 1, ['class': 'form-check-input', 'checked': user.openOnFriday ? true : null]) }} <span class="form-check-label">Jumat</span></label>
		<label class="form-check form-check-inline">{{ tag.inputCheckbox('open_on_saturday', 1, ['class': 'form-check-input', 'checked': user.openOnSaturday ? true : null]) }} <span class="form-check-label">Sabtu</span></label>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jam Operasional (<span class="text-danger">*</span> untuk merchant)</label>
		<div class="input-group">
			<span class="input-group-text">Buka</span>
			{{ tag.selectField('business_opening_hour', businessHours, user.businessOpeningHour, ['class': 'form-select'], null, '') }}
			<span class="input-group-text">Tutup</span>
			{{ tag.selectField('business_closing_hour', businessHours, user.businessClosingHour, ['class': 'form-select'], null, '') }}
		</div>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jam Pengantaran (<span class="text-danger">*</span> untuk merchant)</label>
		{% for hour, label in businessHours %}
			<label class="form-check form-check-inline">{{ tag.inputCheckbox('delivery_hours[]', hour, ['class': 'form-check-input', 'checked': user.deliveryHours and in_array(hour, user.deliveryHours) ? true : null]) }} <span class="form-check-label">{{ label }}</span></label>
		{% endfor %}
	</div>
	{% if user.id %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Registration Date</label>
		{{ user.createdAt }}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kode Aktivasi</label>
		{{ user.activationToken }}
	</div>
	{% endif %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Avatar</label>
		<input class="form-control" type="file" name="new_avatar">
		{% if user.avatar %}
			<br><img src="/assets/image/{{ user.avatar }}"><br>
			<a href="javascript:void(0)" data-id="{{ user.id }}" class="main delete-avatar" title="Delete Avatar">Delete Avatar</a>
		{% endif %}
	</div>
	{% if user.activatedAt %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Aktif</label>
		{{ user.activatedAt }}
	</div>
	{% endif %}
	{% if user.id %}
	<div class="mb-3">
		<label class="form-label fw-semibold">Registration IP</label>
		{{ user.registrationIp }}
	</div>
	{% endif %}
	<div class="mb-3">
		<button type="submit" class="btn btn-primary">SIMPAN</button>
	</div>
{{ tag.close('form') }}
<script>
	let city = document.querySelector('#city_id'), subdistrict = document.querySelector('#subdistrict_id'), village = document.querySelector('#village_id');
	document.querySelector('#province_id')?.addEventListener('change', event => {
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
	document.querySelector('.delete-avatar')?.addEventListener('click', event => {
		if (confirm('Anda yakin menghapus gambar ini ?')) {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/admin/users/' + avatar.dataset.id + '/delete_avatar',
			document.body.appendChild(form),
			form.submit()
		}
	}, false)
</script>
