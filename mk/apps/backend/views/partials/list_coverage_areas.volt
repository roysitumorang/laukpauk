<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/coverage_areas{% if pagination.current > 1%}/index/page:{{ pagination.current }}{% endif %}">Area Operasional</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Area Operasional</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Area Operasional {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'areas']) }}
		<div class="tab-content">
			<div id="areas" class="tab-pane active">
				{{ flashSession.output() }}
				{% if provinces %}
					{{ tag.form(['action': '/admin/users/' ~ user.id ~ '/coverage_areas/create']) }}
						<table class="table table-striped">
							<tr>
								<td>
									<b>Propinsi :</b><br>
									{% if coverageArea.id %}
										{{ coverageArea.village.subdistrict.city.province.name }}
									{% else %}
										{{ tag.selectField('province_id', provinces, provinceId, [], ['id', 'name'], '- pilih -') }}
									{% endif %}
									<br>
									<b>Kecamatan :</b><br>
									{% if coverageArea.id %}
										{{ coverageArea.village.subdistrict.name }}
									{% else %}
										{{ tag.selectField('subdistrict_id', subdistricts, subdistrictId, [], null, '- pilih -') }}
									{% endif %}
								</td>
								<td>
									<b>Kab/Kota :</b><br>
									{% if coverageArea.id %}
										{{ coverageArea.village.subdistrict.city.name }}
									{% else %}
										{{ tag.selectField('city_id', cities, cityId, [], null, '- pilih -') }}
									{% endif %}
									<br>
									<b>Kelurahan :</b><br>
									{% if coverageArea.id %}
										{{ coverageArea.village.name }}
									{% else %}
										{{ tag.selectField('village_id', villages, coverageArea.villageId, []) }}
									{% endif %}
								</td>
								<td>
									<b>Ongkos Kirim :</b><br>
									{{ tag.inputText('shipping_cost', coverageArea.shippingCost, ['placeholder': 'Ongkos Kirim']) }}
								</td>
								<td class="text-end">
									<br>
									<button type="submit" class="btn btn-primary"><i class="fa-solid fa-square-plus"></i> Tambah</button>
								</td>
							</tr>
						</table>
					{{ tag.close('form') }}
				{% endif %}
				{% if coverageAreas %}
					<p style="margin-left:5px" class="text-end">
						<a type="button" href="/admin/users/{{ user.id }}/coverage_areas/update{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}" class="btn btn-primary"><i class="fa-solid fa-pencil"></i> Update Ongkos Kirim</a>
					</p>
				{% endif %}
				<table class="table table-striped">
					<thead>
						<tr>
							<th width="5%"><b>No</b></th>
							<th><b>Propinsi</b></th>
							<th><b>Kabupaten / Kota</b></th>
							<th><b>Kecamatan</b></th>
							<th><b>Kelurahan</b></th>
							<th><b>Ongkos Kirim</b></th>
							<th><b>#</b></th>
						</tr>
					</thead>
					<tbody>
					{% for coverageArea in coverageAreas %}
						<tr>
							<td>{{ coverageArea.rank }}</td>
							<td>{{ coverageArea.provinceName }}</td>
							<td>{{ coverageArea.cityName }}</td>
							<td>{{ coverageArea.subdistrictName }}</td>
							<td>{{ coverageArea.villageName }}</td>
							<td>{% if coverageArea.shippingCost %}Rp. {{ coverageArea.shippingCost | number_format(0, ',', '.') }}{% else %}-{% endif %}</td>
							<td>
								<a href="javascript:void(0)" data-user-id="{{ user.id }}" data-id="{{ coverageArea.villageId }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
							</td>
						</tr>
					{% elsefor %}
						<tr>
							<td colspan="7"><i>Belum ada data</i></td>
						</tr>
					{% endfor %}
					</tbody>
				</table>
				{% if pagination.last > 1 %}
				<div class="weepaging">
					<p>
						<b>Halaman:</b>&nbsp;&nbsp;
						{% for i in pages %}
							{% if i == pagination.current %}
								<b>{{ i }}</b>
							{% else %}
								<a href="/admin/users/{{ user.id }}/coverage_areas{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a>
							{% endif %}
						{% endfor %}
					</p>
				</div>
				{% endif %}
			</div>
		</div>
	</div>
	</div>
</div>
<script>
	let province = document.querySelector('#province_id'), city = document.querySelector('#city_id'), subdistrict = document.querySelector('#subdistrict_id'), village = document.querySelector('#village_id');
	if (province) {
		province.onchange = event => {
			let value = event.target.value;
			city.options.length = 1,
			subdistrict.options.length = 1,
			village.options.length = 0,
			value && fetch('/admin/users/{{ user.id }}/coverage_areas/cities/' + value, { credentials: 'include' }).then(response => response.json()).then(items => {
				items.forEach(item => {
					let option = document.createElement('option');
					option.value = item.id,
					option.appendChild(document.createTextNode(item.name)),
					city.appendChild(option)
				})
			})
		},
		city.onchange = event => {
			let value = event.target.value;
			subdistrict.options.length = 1,
			village.options.length = 0,
			value && fetch('/admin/users/{{ user.id }}/coverage_areas/subdistricts/' + value, { credentials: 'include' }).then(response => response.json()).then(items => {
				items.forEach(item => {
					let option = document.createElement('option');
					option.value = item.id,
					option.appendChild(document.createTextNode(item.name)),
					subdistrict.appendChild(option)
				})
			})
		},
		subdistrict.onchange = event => {
			let value = event.target.value;
			village.options.length = 0,
			value && fetch('/admin/users/{{ user.id }}/coverage_areas/villages/' + value, { credentials: 'include' }).then(response => response.json()).then(items => {
				items.forEach(item => {
					let option = document.createElement('option');
					option.value = item.id,
					option.appendChild(document.createTextNode(item.name)),
					village.appendChild(option)
				})
			})
		}
	}
	document.querySelectorAll('.delete').forEach(item => {
		item.onclick = event => {
			if (confirm('Anda yakin menghapus data ini ?')) {
				let form = document.createElement('form'), dataset = event.target.parentNode.dataset;
				form.method = 'POST',
				form.action = '/admin/coverage_areas/' + dataset.id + '/delete/user_id:' + dataset.userId + '?next={{ request.get('_url') }}',
				document.body.appendChild(form),
				form.submit()
			}
		}
	})
</script>
