{{ flashSession.output() }}
<form method="POST" action="{{ action }}" enctype="multipart/form-data">
	<div class="mb-3">
		<label class="form-label fw-semibold">Password Baru <span class="text-danger">*</span></label>
		<input class="form-control" type="password" name="new_password" placeholder="Password baru">
		{% if user.id %}
		<div class="form-text">Kosongkan jika Anda tidak ingin mengubah password lama</div>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Password Baru Sekali Lagi <span class="text-danger">*</span></label>
		<input class="form-control" type="password" name="new_password_confirmation" placeholder="Password baru sekali lagi">
		{% if user.id %}
		<div class="form-text">Kosongkan jika Anda tidak ingin mengubah password lama</div>
		{% endif %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nama <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="name" value="{{ user.name }}" placeholder="Nama">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Nomor HP <span class="text-danger">*</span></label>
		<input class="form-control" type="text" name="mobile_phone" value="{{ user.mobilePhone }}" placeholder="Nomor HP">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Jenis Kelamin</label>
		{% for gender in genders %}
		<label class="form-check form-check-inline"><input class="form-check-input" type="radio" name="gender" value={{ gender }}{% if user.gender == gender %} checked{% endif %}> <span class="form-check-label">{{ gender }}</span></label>
		{% endfor %}
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Tanggal Lahir</label>
		<input type="date" name="date_of_birth" value="{{ user.dateOfBirth }}" class="form-control form-30">
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Alamat</label>
		<textarea class="form-control" name="address" rows="5" placeholder="Alamat">{{ user.address }}</textarea>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Propinsi <span class="text-danger">*</span></label>
		<select class="form-select" name="province_id" id="province_id">
		{% for id, name in provinces %}
			<option value="{{ id }}"{% if user.village.subdistrict.city.provinceId == id %} selected{% endif %}>{{ name }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kabupaten / Kota <span class="text-danger">*</span></label>
		<select class="form-select" name="city_id" id="city_id">
		{% for id, name in currentCities %}
			<option value="{{ id }}"{% if user.village.subdistrict.cityId == id %} selected{% endif %}>{{ name }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kecamatan <span class="text-danger">*</span></label>
		<select class="form-select" name="subdistrict_id" id="subdistrict_id">
		{% for id, name in currentSubdistricts %}
			<option value="{{ id }}"{% if user.village.subdistrictId == id %} selected{% endif %}>{{ name }}</option>
		{% endfor %}
		</select>
	</div>
	<div class="mb-3">
		<label class="form-label fw-semibold">Kelurahan <span class="text-danger">*</span></label>
		<select class="form-select" name="village_id" id="village_id">
		{% for id, name in currentVillages %}
			<option value="{{ id }}"{% if user.villageId == id %} selected{% endif %}>{{ name }}</option>
		{% endfor %}
		</select>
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
</form>
<script>
	let cities = {{ cities | json_encode }}, subdistricts = {{ subdistricts | json_encode }}, villages = {{ villages | json_encode }}, province = document.getElementById('province_id'), city = document.getElementById('city_id'), subdistrict = document.getElementById('subdistrict_id'), village = document.getElementById('village_id'), avatar = document.querySelector('.delete-avatar');
	province.onchange = () => {
		let current_cities = cities[province.value], new_options = '';
		for (var i in current_cities) {
			new_options += '<option value="' + i + '">' + current_cities[i] + '</option>'
		}
		city.innerHTML = new_options
	}
	city.onchange = () => {
		let current_subdistricts = subdistricts[city.value], new_options = '';
		for (var i in current_subdistricts) {
			new_options += '<option value="' + i + '">' + current_subdistricts[i] + '</option>'
		}
		subdistrict.innerHTML = new_options
	}
	subdistrict.onchange = () => {
		let current_villages = villages[subdistrict.value], new_options = '';
		for (var i in current_villages) {
			new_options += '<option value="' + i + '">' + current_villages[i] + '</option>'
		}
		village.innerHTML = new_options
	}
	avatar.onclick = () => {
		if (confirm('Anda yakin menghapus gambar ini ?')) {
			let form = document.createElement('form');
			form.method = 'POST',
			form.action = '/users/' + avatar.dataset.id + '/update/delete_avatar:1',
			document.body.appendChild(form),
			form.submit()
		}
	}
</script>
