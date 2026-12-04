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
		<table class="table table-striped">
			<tr>
				<td>
					<input type="text" name="keyword" value="{{ keyword }}" placeholder="Merchant">
					<button type="submit" class="btn btn-primary"><i class="fa-solid fa-magnifying-glass"></i> CARI</button>
					<strong>{{ page.totalItems }} Merchant</strong>
				</td>
			</tr>
		</table>
	</form>
	<form method="POST" action="/admin/operations/update_all{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
		<table class="table table-striped">
			<tr>
				<td>
					<input type="checkbox" name="open_on_sunday" value="1"> Minggu
					<input type="checkbox" name="open_on_monday" value="1"> Senin
					<input type="checkbox" name="open_on_tuesday" value="1"> Selasa
					<input type="checkbox" name="open_on_wednesday" value="1"> Rabu
					<input type="checkbox" name="open_on_thursday" value="1"> Kamis
					<input type="checkbox" name="open_on_friday" value="1"> Jumat
					<input type="checkbox" name="open_on_saturday" value="1"> Sabtu
					<button type="submit" class="btn btn-danger"><i class="fa-solid fa-triangle-exclamation"></i> SIMPAN UNTUK SEMUA MERCHANT</button>
				</td>
			</tr>
		</table>
	</form>
	<form method="POST" action="/admin/operations/update{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">
		<table class="table table-striped">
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
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_sunday]" value="1"> Minggu
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_monday]" value="1"> Senin
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_tuesday]" value="1"> Selasa
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_wednesday]" value="1"> Rabu
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_thursday]" value="1"> Kamis
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_friday]" value="1"> Jumat
						<input type="checkbox" name="merchants[{{ merchant.id }}][open_on_saturday]" value="1"> Sabtu
						<br>
						Jam :
						<br>
						Buka
						<select name="merchants[{{ merchant.id }}][business_opening_hour]">
							<option value="">-</option>
							{% for hour, label in businessHours %}
								<option value="{{ hour }}"{% if merchant.businessOpeningHour == hour %} selected{% endif %}>{{ label }}</option>
							{% endfor %}
						</select>
						- Tutup
						<select name="merchants[{{ merchant.id }}][business_closing_hour]">
							<option value="">-</option>
							{% for hour, label in businessHours %}
								<option value="{{ hour }}"{% if merchant.businessClosingHour == hour %} selected{% endif %}>{{ label }}</option>
							{% endfor %}
						</select>
						<br>
						Pengantaran :
						<br>
						{% for hour, label in businessHours %}
						<input type="checkbox" name="merchants[{{ merchant.id }}][delivery_hours][]" value="{{ hour }}"{% if in_array(hour, merchant.deliveryHours) %} checked{% endif %}> {{ label }}&nbsp;&nbsp;
						{% endfor %}
						<br>
						Minimal Order :
						<br>
						<input type="text" name="merchants[{{ merchant.id }}][minimum_purchase]" value="{{ merchant.minimumPurchase }}">
						<br>
						Alamat :
						<br>
						<input type="text" name="merchants[{{ merchant.id }}][address]" value="{{ merchant.address }}">
					</td>
				</tr>
			{% elsefor %}
				<tr>
					<td colspan="3"><i>Belum ada produk</i></td>
				</tr>
			{% endfor %}
			</tbody>
		</table>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</form>
	{% if page.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == page.current %}
				<b>{{ i }}</b>
				{% else %}
				<a href="/admin/operations/index{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if i > 1 %}/page:{{ i }}{% endif %}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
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
