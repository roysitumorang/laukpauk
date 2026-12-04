<div class="table-responsive">
	<table class="table table-striped align-middle">
		<thead>
			<tr>
				<th class="text-center" width="5%"><b>No</b></th>
				<th class="text-center"><b>Nama</b></th>
				<th class="text-center"><b>Nilai</b></th>
				<th class="text-center"><b>#</b></th>
			</tr>
		</thead>
		<tbody>
		{% for setting in settings %}
			<tr>
				<td class="text-end">{{ setting.rank }}</td>
				<td>{{ setting.name }}</td>
				<td>{{ setting.value }}</td>
				<td class="text-center">
					<a href="/admin/settings/update/{{ setting.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" title="Update"><i class="fa-solid fa-pencil fa-2x"></i></a>
				</td>
			</tr>
		{% elsefor %}
			<tr>
				<td colspan="4"><i>Belum ada setting</i></td>
			</tr>
		{% endfor %}
		</tbody>
	</table>
</div>
{% if page.last > 1 %}
<nav aria-label="Halaman">
	<ul class="pagination pagination-sm flex-wrap mb-0">
		{% for i in pages %}
		{% if i == page.current %}
		<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
		{% else %}
		<li class="page-item"><a class="page-link" href="/admin/settings{% if i > 1 %}/index/page:{{ i }}{% endif %}">{{ i }}</a></li>
		{% endif %}
		{% endfor %}
	</ul>
</nav>
{% endif %}
