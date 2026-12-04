<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/operations">Hari Jam Operasional</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Hari Jam Operasional</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Hari Jam Operasional</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="GET" action="/admin/operations/index" id="search">
		<div class="mb-3">
			<input class="form-control" type="text" name="keyword" value="{{ keyword }}" placeholder="Merchant">
			<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
			<strong>{{ page.totalItems }} Merchant</strong>
		</div>
	</form>
	<form method="POST" action="/admin/operations/update_all{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
		<div class="mb-3">
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_sunday" value="1"> <span class="form-check-label">Minggu</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_monday" value="1"> <span class="form-check-label">Senin</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_tuesday" value="1"> <span class="form-check-label">Selasa</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_wednesday" value="1"> <span class="form-check-label">Rabu</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_thursday" value="1"> <span class="form-check-label">Kamis</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_friday" value="1"> <span class="form-check-label">Jumat</span></label>
			<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="open_on_saturday" value="1"> <span class="form-check-label">Sabtu</span></label>
			<button type="submit" class="btn btn-danger"><i class="fa-solid fa-triangle-exclamation"></i> SIMPAN UNTUK SEMUA MERCHANT</button>
		</div>
	</form>
	<form method="POST" action="/admin/operations/update{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
		<div class="table-responsive">
			<table class="table table-striped align-middle">
				<thead>
					<tr>
						<th width="25" class="text-center">No</th>
						<th class="text-center">Nama</th>
						<th class="text-center">Operasional</th>
					</tr>
				</thead>
				<tbody>
				{% for merchant in merchants %}
					<tr>
						<td class="text-end">{{ merchant.rank }}</td>
						<td>{{ merchant.company }}</td>
						<td>
							Hari :
							<br>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_sunday]" value="1"> <span class="form-check-label">Minggu</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_monday]" value="1"> <span class="form-check-label">Senin</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_tuesday]" value="1"> <span class="form-check-label">Selasa</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_wednesday]" value="1"> <span class="form-check-label">Rabu</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_thursday]" value="1"> <span class="form-check-label">Kamis</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_friday]" value="1"> <span class="form-check-label">Jumat</span></label>
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][open_on_saturday]" value="1"> <span class="form-check-label">Sabtu</span></label>
							<br>
							Jam :
							<br>
							<div class="input-group input-group-sm">
								<span class="input-group-text">Buka</span>
								<select class="form-select" name="merchants[{{ merchant.id }}][business_opening_hour]">
									<option value="">-</option>
									{% for hour, label in businessHours %}
										<option value="{{ hour }}"{% if merchant.businessOpeningHour == hour %} selected{% endif %}>{{ label }}</option>
									{% endfor %}
								</select>
								<span class="input-group-text">Tutup</span>
								<select class="form-select" name="merchants[{{ merchant.id }}][business_closing_hour]">
									<option value="">-</option>
									{% for hour, label in businessHours %}
										<option value="{{ hour }}"{% if merchant.businessClosingHour == hour %} selected{% endif %}>{{ label }}</option>
									{% endfor %}
								</select>
							</div>
							<br>
							Pengantaran :
							<br>
							{% for hour, label in businessHours %}
							<label class="form-check form-check-inline"><input class="form-check-input" type="checkbox" name="merchants[{{ merchant.id }}][delivery_hours][]" value="{{ hour }}"{% if in_array(hour, merchant.deliveryHours) %} checked{% endif %}> <span class="form-check-label">{{ label }}</span></label>
							{% endfor %}
							<br>
							Minimal Order :
							<br>
							<input class="form-control" type="text" name="merchants[{{ merchant.id }}][minimum_purchase]" value="{{ merchant.minimumPurchase }}">
							<br>
							Alamat :
							<br>
							<input class="form-control" type="text" name="merchants[{{ merchant.id }}][address]" value="{{ merchant.address }}">
						</td>
					</tr>
				{% elsefor %}
					<tr>
						<td colspan="3"><i>Belum ada produk</i></td>
					</tr>
				{% endfor %}
				</tbody>
			</table>
		</div>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</form>
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/operations/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	let search = document.getElementById('search'), url = search.action, replacement = {' ': '+', ':': '', '\/': ''};
	search.addEventListener('submit', event => {
		event.preventDefault();
		if (search.keyword.value) {
			url += '/keyword:' + search.keyword.value.trim().replace(/ |:|\//g, match => {
				return replacement[match];
			});
		}
		location.href = url;
	}, false);
</script>
