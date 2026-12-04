<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/coverage_areas/update{% if pagination.current > 1%}/page:{{ pagination.current }}{% endif %}">Update Area Operasional</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Area Operasional</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Area Operasional {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'areas']) }}
		<div class="tab-content">
			<div id="areas" class="tab-pane active">
				{{ flashSession.output() }}
				{% if coverageAreas %}
					{{ tag.form(['action': '/admin/users/' ~ user.id ~ '/coverage_areas/update' ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
				{% endif %}
				<div class="table-responsive">
					<table class="table table-striped align-middle">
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
								<td>
									{{ coverageArea.rank }}
								</td>
								<td>{{ coverageArea.provinceName }}</td>
								<td>{{ coverageArea.cityName }}</td>
								<td>{{ coverageArea.subdistrictName }}</td>
								<td>{{ coverageArea.villageName }}</td>
								<td>
									{{ tag.inputText('shipping_cost[' ~ coverageArea.id ~']', coverageArea.shippingCost, ['class': 'form-control', 'placeholder': 'Ongkos Kirim']) }}
								</td>
								<td>
									<a href="javascript:void(0)" data-user-id="{{ user.id }}" data-id="{{ coverageArea.villageId }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
								</td>
							</tr>
							{% if loop.last %}
								<tr>
									<td colspan="7" class="text-end">
										<button type="submit" class="btn btn-primary">SIMPAN</button>
									</td>
								</tr>
							{% endif %}
						{% elsefor %}
							<tr>
								<td colspan="7"><i>Belum ada data</i></td>
							</tr>
						{% endfor %}
						</tbody>
					</table>
				</div>
				{% if coverageAreas %}
					{{ tag.close('form') }}
				{% endif %}
				{% if pagination.last > 1 %}
				<nav aria-label="Halaman">
					<ul class="pagination pagination-sm flex-wrap mb-0">
						{% for i in pages %}
						{% if i == pagination.current %}
						<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
						{% else %}
						<li class="page-item"><a class="page-link" href="/admin/users/{{ user.id }}/coverage_areas/update{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
						{% endif %}
						{% endfor %}
					</ul>
				</nav>
				{% endif %}
			</div>
		</div>
	</div>
</div>
</div>
