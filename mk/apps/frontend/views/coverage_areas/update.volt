<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/coverage_areas/update{% if page.current > 1%}/page:{{ page.current }}{% endif %}">Update Area Operasional</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Update Area Operasional</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Area Operasional</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	{% if coverageAreas %}
	<form method="POST" action="/coverage_areas/update{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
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
							<input type="hidden" name="id[]" value="{{ coverageArea.id }}">
						</td>
						<td>{{ coverageArea.provinceName }}</td>
						<td>{{ coverageArea.cityName }}</td>
						<td>{{ coverageArea.subdistrictName }}</td>
						<td>{{ coverageArea.villageName }}</td>
						<td>
							<input class="form-control" type="text" name="shipping_cost[]" value="{{ coverageArea.shippingCost }}" placeholder="Ongkos Kirim">
						</td>
						<td>
							<a href="javascript:void(0)" data-user-id="{{ user.id }}" data-id="{{ coverageArea.villageId }}" class="delete" title="Hapus"><i class="fa-regular fa-trash-can fa-2x"></i></a>
						</td>
					</tr>
				{% elsefor %}
					<tr>
						<td colspan="7"><i>Belum ada area operasional</i></td>
					</tr>
				{% endfor %}
				{% if coverageAreas %}
					<tr>
						<td colspan="7" class="text-end">
							<button type="submit" class="btn btn-primary">SIMPAN</button>
						</td>
					</tr>
				{% endif %}
				</tbody>
			</table>
		</div>
	{% if coverageAreas %}
	</form>
	{% endif %}
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/coverage_areas/update{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
</div>
</div>
